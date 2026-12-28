package weblist

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/niranjangirhe/fetchup/internal/store"
)

func TestIs(t *testing.T) {
	for address, want := range map[string]bool{
		"https://list.onrender.com":                   true,
		" HTTPS://list.onrender.com/items/td_abc123 ": true,
		"list.onrender.com":                           true,
		"list.onrender.com/mcp":                       true,
		"postgresql://me:x@db.example.com/list":       false,
		"psql 'postgresql://me@db.example.com/list'":  false,
		"me@db.example.com":                           false,
		"":                                            false,
	} {
		if got := Is(address); got != want {
			t.Errorf("Is(%q) = %v", address, got)
		}
	}
}

func TestAddress(t *testing.T) {
	const key = "a/b+c=d@e:f 0123456789"
	saved, err := Address("https://List.onrender.com/mcp", key, "")
	if err != nil {
		t.Fatal(err)
	}
	base, got, err := Split(saved)
	if err != nil || base.String() != "https://list.onrender.com" || got != key {
		t.Errorf("split = %v %q %v", base, got, err)
	}
	// Without a key, the saved one: only for the same server.
	if again, err := Address("list.onrender.com", "", saved); err != nil || again != saved {
		t.Errorf("the saved key wasn't used: %v", err)
	}
	for entered, code := range map[string]string{
		"https://other.onrender.com":     "no_password",
		"http://list.onrender.com":       "bad_address",
		"https://":                       "bad_address",
		"https://list.onrender.com:8443": "no_password",
	} {
		if _, err := Address(entered, "", saved); store.AsProblem(err) == nil || store.AsProblem(err).Code != code {
			t.Errorf("Address(%q) = %v, want %s", entered, err, code)
		}
	}
	if _, _, err := Split("https://:hun%ter2@list"); err == nil || strings.Contains(err.Error(), "ter2") {
		t.Errorf("a broken address: %v", err)
	}
}

func TestCheck(t *testing.T) {
	defer func(a, b time.Duration) { wakeTime, wakePause = a, b }(wakeTime, wakePause)
	wakeTime, wakePause = 10*time.Second, time.Millisecond

	const key = "the-right-key"
	var asleep atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if asleep.Add(-1) >= 0 {
			http.Error(w, "<html>starting</html>", http.StatusBadGateway)
			return
		}
		w.Write([]byte(`{"app":"todo-for-ai","ok":true,"version":"1"}`))
	})
	mux.HandleFunc("GET /api/v1/list", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `{"schema":%d,"items":7}`, store.LatestVersion())
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	check := func(url, key string) (*store.Report, *store.Problem) {
		t.Helper()
		a, err := Address(url, key, "")
		if err != nil {
			t.Fatal(err)
		}
		r, err := Check(context.Background(), a)
		return r, store.AsProblem(err)
	}
	asleep.Store(3)
	if r, p := check(s.URL, key); p != nil || r.Items != 7 || !r.HasList {
		t.Errorf("a server that was asleep: %+v %+v", r, p)
	}
	if _, p := check(s.URL, "wrong"); p == nil || p.Code != "wrong_password" {
		t.Errorf("wrong key: %+v", p)
	}

	// Another website: found out at once, and it never sees the key.
	var seen atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			seen.Store(true)
		}
		http.Redirect(w, r, s.URL+r.URL.Path, http.StatusFound)
	}))
	defer other.Close()
	if _, p := check(other.URL, key); p == nil || p.Code != "bad_address" || seen.Load() {
		t.Errorf("another website: %+v, saw the key: %v", p, seen.Load())
	}
}
