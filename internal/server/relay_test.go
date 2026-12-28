package server_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/niranjangirhe/fetchup/internal/localserver"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/testutil"
)

// startRelay is a server on this computer whose list is on the web server at
// address.
func startRelay(t *testing.T, address, key string) *httptest.Server {
	t.Helper()
	to, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.NewRelay(to, key, server.Options{
		Token: testutil.Token, Version: "test", UserName: "sam", BaseURL: "http://127.0.0.1",
		Agents: func() []string { return []string{"Claude Code"} },
	})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func ask(t *testing.T, method, url, body string, h map[string]string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, string(b)
}

func TestRelay(t *testing.T) {
	web := startOnline(t)
	here := startRelay(t, web.url, onlineKey)
	token := map[string]string{"Authorization": "Bearer " + testutil.Token}

	// Live updates come through as they happen.
	req, _ := http.NewRequest("GET", here.URL+"/api/v1/events", nil)
	req.Header.Set("Authorization", token["Authorization"])
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	stream, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()

	// People and agents keep their names.
	code, h, body := ask(t, "POST", here.URL+"/api/v1/items", `{"title":"From the app"}`, token)
	if code != http.StatusCreated || !strings.Contains(body, `"name":"sam"`) {
		t.Fatalf("create = %d %s", code, body)
	}
	if h.Get("Strict-Transport-Security") != "" {
		t.Error("a header about the web server came through")
	}
	claude := testutil.Connect(t, here.URL, "claude-code", "")
	out := testutil.MustCall(t, claude, "create_item", map[string]any{"title": "From an agent", "summary": "s"})
	id := idRe.FindString(out)
	if _, _, body := ask(t, "GET", here.URL+"/api/v1/items/"+id, "", token); !strings.Contains(body, `"name":"claude-code"`) {
		t.Errorf("the agent's name is lost: %s", body)
	}
	events := bufio.NewScanner(stream.Body)
	for events.Scan() && !strings.HasPrefix(events.Text(), "event: change") {
	}
	if err := events.Err(); err != nil {
		t.Errorf("no live update: %v", err)
	}

	// What is about this computer is answered here.
	if _, _, body := ask(t, "GET", here.URL+"/api/v1/agents", "", token); !strings.Contains(body, "Claude Code") {
		t.Errorf("agents = %s", body)
	}
	if _, _, body := ask(t, "GET", here.URL+"/api/v1/sync", "", token); !strings.Contains(body, `"on":false`) {
		t.Errorf("sync = %s", body)
	}
	// The web server's own problem is told, not hidden by its good health.
	if h, err := localserver.Probe(context.Background(), here.URL); err != nil || h.Problem != "" {
		t.Errorf("health = %+v %v", h, err)
	}

	// The guards of a local server stay.
	for name, h := range map[string]map[string]string{
		"no token":       {},
		"the web key":    {"Authorization": "Bearer " + onlineKey},
		"cross-site":     {"Authorization": token["Authorization"], "Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example.com"},
		"another cookie": {"Cookie": "tfa_session=1.abc"},
	} {
		if code, _, _ := ask(t, "POST", here.URL+"/api/v1/items", `{"title":"no"}`, h); code != 401 && code != 403 {
			t.Errorf("%s = %d", name, code)
		}
	}
}

func TestRelayProblems(t *testing.T) {
	token := map[string]string{"Authorization": "Bearer " + testutil.Token}
	health := func(s *httptest.Server) string {
		t.Helper()
		h, err := localserver.Probe(context.Background(), s.URL)
		if err != nil {
			t.Fatal(err)
		}
		return h.Problem
	}
	web := startOnline(t)
	gone := httptest.NewServer(nil)
	gone.Close()
	starting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>starting</html>", http.StatusBadGateway)
	}))
	defer starting.Close()
	for name, c := range map[string]struct{ url, key, want string }{
		"wrong key": {web.url, "another key", "access key"},
		"gone":      {gone.URL, onlineKey, "Can’t reach"},
		"starting":  {starting.URL, onlineKey, "asleep"},
	} {
		s := startRelay(t, c.url, c.key)
		// Never a 401: this computer's token is right.
		code, _, body := ask(t, "GET", s.URL+"/api/v1/items", "", token)
		if code != http.StatusServiceUnavailable || !strings.Contains(body, "database_unavailable") || !strings.Contains(body, c.want) {
			t.Errorf("%s = %d %s", name, code, body)
		}
		if p := health(s); !strings.Contains(p, c.want) {
			t.Errorf("%s: health = %q", name, p)
		}
	}
}
