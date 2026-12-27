package server_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/pgtest"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/store"
	"github.com/niranjangirhe/fetchup/internal/webui"
)

const onlineKey = "q3v+Zx/0123456789abcdefghijklmnopqrstuvwxyz="

// online is a client of a server on the internet: it names a public host and
// doesn't follow redirects.
type online struct {
	t   *testing.T
	url string
}

func (o online) do(method, path string, form url.Values, h map[string]string) (*http.Response, string) {
	o.t.Helper()
	req, err := http.NewRequest(method, o.url+path, strings.NewReader(form.Encode()))
	if err != nil {
		o.t.Fatal(err)
	}
	req.Host = "list.example.com"
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		o.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func startOnline(t *testing.T) online {
	t.Helper()
	db, err := store.Open(context.Background(), pgtest.NewDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.Handler(core.New(db), server.Options{
		Token: onlineKey, Version: "test", UserName: "me", BaseURL: "https://list.example.com", Online: true,
		Problem: func() (string, string) { return "no route to db.example.com", "user sam" },
	})
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(h)
	t.Cleanup(func() { hs.Close(); db.Close() })
	return online{t, hs.URL}
}

func TestOnlineSignIn(t *testing.T) {
	o := startOnline(t)

	// Signed out: pages lead to the sign-in page, and the list stays closed.
	resp, _ := o.do("GET", "/items/td_abc123?view=done", nil, nil)
	if to := resp.Header.Get("Location"); resp.StatusCode != http.StatusSeeOther || to != "/sign-in?next=%2Fitems%2Ftd_abc123%3Fview%3Ddone" {
		t.Fatalf("a page = %d to %q", resp.StatusCode, to)
	}
	for _, p := range []string{"/api/v1/items", "/api/v1/events"} {
		if resp, _ := o.do("GET", p, nil, nil); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without signing in = %d", p, resp.StatusCode)
		}
	}
	if resp, _ := o.do("POST", "/mcp", nil, nil); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("/mcp without the key = %d", resp.StatusCode)
	}
	resp, body := o.do("GET", "/sign-in?next=%2Fitems%2Ftd_abc123", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `value="/items/td_abc123"`) {
		t.Fatalf("sign-in page = %d %s", resp.StatusCode, body)
	}
	if resp.Header.Get("Content-Security-Policy") == "" || resp.Header.Get("Strict-Transport-Security") == "" || resp.Header.Get("X-Robots-Tag") == "" {
		t.Errorf("headers = %v", resp.Header)
	}

	// A wrong key, no key and a form on another site don't sign in.
	for _, key := range []string{"wrong", "", onlineKey[1:]} {
		resp, body := o.do("POST", "/sign-in", url.Values{"key": {key}}, nil)
		if resp.StatusCode != http.StatusUnauthorized || len(resp.Cookies()) != 0 || !strings.Contains(body, "isn’t the access key") {
			t.Errorf("key %q = %d, cookies %v", key, resp.StatusCode, resp.Cookies())
		}
	}
	right := url.Values{"key": {" " + onlineKey + "\n"}, "next": {"/items/td_abc123"}}
	if resp, _ := o.do("POST", "/sign-in", right, map[string]string{"Origin": "https://evil.example.com", "Sec-Fetch-Site": "cross-site"}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a form on another site = %d", resp.StatusCode)
	}

	// The right one does, with spaces from copying too.
	resp, _ = o.do("POST", "/sign-in", right, map[string]string{"Origin": "https://list.example.com", "Sec-Fetch-Site": "same-origin"})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/items/td_abc123" || len(resp.Cookies()) != 1 {
		t.Fatalf("sign in = %d to %q, cookies %v", resp.StatusCode, resp.Header.Get("Location"), resp.Cookies())
	}
	c := resp.Cookies()[0]
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie = %v", c)
	}
	signedIn := map[string]string{"Cookie": c.Name + "=" + c.Value}
	for _, p := range []string{"/", "/items/td_abc123", "/api/v1/items"} {
		if resp, _ := o.do("GET", p, nil, signedIn); resp.StatusCode != http.StatusOK {
			t.Errorf("%s signed in = %d", p, resp.StatusCode)
		}
	}
	if resp, _ := o.do("GET", "/sign-in", nil, signedIn); resp.Header.Get("Location") != "/" {
		t.Errorf("sign-in page when signed in = %d", resp.StatusCode)
	}

	// It never leads to another site.
	resp, _ = o.do("POST", "/sign-in", url.Values{"key": {onlineKey}, "next": {"//evil.example.com"}}, nil)
	if to := resp.Header.Get("Location"); to != "/" {
		t.Errorf("next on another site leads to %q", to)
	}
}

// Apps and icon services ask for the icon without signing in.
func TestOnlineIcons(t *testing.T) {
	if !webui.Built() {
		t.Skip("viewer not built")
	}
	o := startOnline(t)
	for path, kind := range map[string]string{"/favicon.ico": "image/x-icon", "/favicon.png": "image/png", "/favicon.svg": "image/svg+xml"} {
		resp, _ := o.do("GET", path, nil, nil)
		// Windows has another name for the first one.
		got := strings.Replace(resp.Header.Get("Content-Type"), "vnd.microsoft.icon", "x-icon", 1)
		if resp.StatusCode != http.StatusOK || got != kind {
			t.Errorf("%s = %d %s", path, resp.StatusCode, got)
		}
	}
}

// Agents on the internet, such as Claude's connectors, name the website they
// belong to. What lets them in is the key, and nothing else does.
func TestOnlineAgents(t *testing.T) {
	o := startOnline(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	call := func(h map[string]string) (int, string) {
		t.Helper()
		req, err := http.NewRequest("POST", o.url+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "list.example.com"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		for k, v := range h {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	resp, _ := o.do("POST", "/sign-in", url.Values{"key": {onlineKey}}, nil)
	cookie := resp.Cookies()[0].Name + "=" + resp.Cookies()[0].Value

	for name, origin := range map[string]string{"no website": "", "claude.ai": "https://claude.ai"} {
		h := map[string]string{"Authorization": "Bearer " + onlineKey}
		if origin != "" {
			h["Origin"] = origin
		}
		if code, body := call(h); code != http.StatusOK || !strings.Contains(body, "create_item") {
			t.Errorf("%s, with the key = %d %.200s", name, code, body)
		}
		h["Authorization"] = "Bearer wrong"
		if code, _ := call(h); code != http.StatusUnauthorized {
			t.Errorf("%s, with a wrong key = %d", name, code)
		}
		// A web page can't use the sign-in of the browser it is open in.
		delete(h, "Authorization")
		h["Cookie"] = cookie
		if code, _ := call(h); code != http.StatusUnauthorized {
			t.Errorf("%s, with the cookie = %d", name, code)
		}
	}

	body = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
	if code, got := call(map[string]string{"Authorization": "Bearer " + onlineKey}); code != http.StatusOK || !strings.Contains(got, `"src":"https://list.example.com/favicon.png"`) {
		t.Errorf("initialize = %d %s", code, got)
	}
}

// Strangers can't stop it, and don't learn about the database.
func TestOnlineTellsNothing(t *testing.T) {
	o := startOnline(t)
	if resp, _ := o.do("POST", "/api/v1/admin/shutdown", nil, map[string]string{"Authorization": "Bearer " + onlineKey}); resp.StatusCode != http.StatusNotImplemented {
		t.Errorf("shutdown = %d", resp.StatusCode)
	}
	leaks := func(where, body string) {
		t.Helper()
		if strings.Contains(body, "example.com") || strings.Contains(body, "sam") {
			t.Errorf("%s says %q", where, body)
		}
	}
	resp, body := o.do("GET", "/health", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "log of this server") {
		t.Errorf("health = %d %s", resp.StatusCode, body)
	}
	leaks("health", body)

	g := server.NewGate(server.Options{Token: onlineKey, Online: true})
	g.Fail("no route to db.example.com", "user sam")
	hs := httptest.NewServer(g)
	defer hs.Close()
	o.url = hs.URL
	for path, want := range map[string]int{"/": 503, "/sign-in": 503, "/api/v1/items": 503, "/health": 200} {
		resp, body := o.do("GET", path, nil, nil)
		if resp.StatusCode != want {
			t.Errorf("%s without a database = %d", path, resp.StatusCode)
		}
		leaks(path, body)
	}
}
