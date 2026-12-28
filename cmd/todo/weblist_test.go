package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/niranjangirhe/fetchup/internal/config"
	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/pgtest"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/store"
	"github.com/niranjangirhe/fetchup/internal/testutil"
)

// webKey has "hunter2" in it, so program.run notices if it is shown.
const webKey = "hunter2/+=0123456789abcdefghijklmnopqrstuvwxyz"

// startWeb is Fetchup's web version on a host.
func startWeb(t *testing.T) (*httptest.Server, *core.Service) {
	t.Helper()
	db, err := store.Open(context.Background(), pgtest.NewDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	svc := core.New(db)
	h, err := server.Handler(svc, server.Options{Token: webKey, Version: "test", UserName: "me", Online: true})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(h)
	t.Cleanup(func() { s.CloseClientConnections(); s.Close(); db.Close() })
	return s, svc
}

// The list on a web server: tested, switched to, copied both ways and left.
func TestListOnAWebServer(t *testing.T) {
	p := newProgram(t)
	host, there := startWeb(t)
	u, _ := url.Parse(host.URL)
	line := testutil.StartProxy(t, u.Host)
	address := "http://" + line.Address
	add := func(title string) {
		t.Helper()
		_, ok := p.run("", "add", title, "--summary", "s", "--repo", "github.com/acme/app")
		p.must(ok, "add "+title, nil)
	}
	titles := func() string {
		t.Helper()
		l, err := there.List(context.Background(), core.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(l.Items)
		return string(b)
	}
	target := func(key string) string {
		b, _ := json.Marshal(map[string]string{"address": address + "/mcp", "password": key})
		return string(b)
	}
	add("one")
	add("two")

	a := p.json(target("another key"), "config", "set", "database", "online", "--stdin")
	p.must(!a.OK && a.Code == "wrong_password", "wrong key", a)
	p.must(p.status().Database == "local", "after a failed switch", p.status())
	a = p.json(target(webKey), "config", "test", "database", "online", "--stdin")
	p.must(a.OK && a.HasList && a.Items == 0, "test", a)
	a = p.json(target(webKey), "copy", "--to", "online", "--stdin", "--dry-run")
	p.must(a.OK && a.Items == 2 && a.Projects == 1, "count before switching", a)
	p.must(!strings.Contains(titles(), "one"), "counting copied something", titles())

	a = p.json(target(webKey), "config", "set", "database", "online", "--stdin")
	p.must(a.OK, "switch", a)
	s := p.status()
	p.must(s.Database == "127.0.0.1" && s.Running && s.Problem == "" && s.OnlineAddress == address, "status", s)
	a = p.json("", "copy", "--from", "local")
	p.must(a.OK && a.Items == 2 && a.Projects == 1, "copy there", a)
	a = p.json("", "copy", "--from", "local")
	p.must(a.OK && a.Items == 0 && a.Skipped == 2, "copy again", a)
	add("three")
	arrives := func(title string) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); !strings.Contains(titles(), `"`+title+`"`); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s isn't on the web server: %s", title, titles())
			}
		}
	}
	arrives("one")
	arrives("three")

	// Another device's change gets here by itself, and from here on the list
	// works without a connection, also after a start without one.
	here := func(title string) bool {
		out, ok := p.list()
		return ok && strings.Contains(out, `"`+title+`"`)
	}
	sam := core.Author{Type: core.AuthorHuman, Name: "sam"}
	if _, err := there.Create(context.Background(), core.CreateInput{Title: "from the page", Summary: "s", Author: sam}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(30 * time.Second); !here("from the page"); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the change on the web server doesn't get here")
		}
	}
	// The first answers may still come from the web server itself. Without a
	// connection only the copy can answer, once it is complete.
	cfg, err := config.Load(p.home)
	if err != nil {
		t.Fatal(err)
	}
	(&computer{program: p, cfg: cfg}).synced()
	line.SetOff(true)
	for end := time.Now().Add(30 * time.Second); !here("one"); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the copy doesn't take over")
		}
	}
	add("without a connection")
	_, ok := p.run("", "server", "stop")
	p.must(ok, "stop", nil)
	_, ok = p.run("", "server", "start")
	p.must(ok, "start without a connection", nil)
	p.must(here("one") && here("without a connection"), "the list without a connection", nil)
	a = p.json("", "config", "set", "database", "local")
	p.must(!a.OK && a.Code == "unsent", "leaving with something unsent", a)
	line.SetOff(false)
	_, ok = p.run("", "sync")
	p.must(ok, "sync", nil)
	arrives("without a connection")
	if l, err := there.List(context.Background(), core.ListFilter{Query: "two"}); err != nil || len(l.Items) != 1 {
		t.Errorf("search there: %+v %v", l, err)
	}

	a = p.json("", "config", "set", "database", "local")
	p.must(a.OK && a.Items == 2, "switch back", a)
	a = p.json("", "copy", "--from", "online", "--dry-run")
	p.must(a.OK && a.Items == 3 && a.Skipped == 2, "count to copy here", a)
	a = p.json("", "copy", "--from", "online")
	p.must(a.OK && a.Items == 3 && a.Skipped == 2, "copy here", a)

	// The saved address and key work without typing them again; from one
	// online list to another too.
	a = p.json("", "config", "set", "database", "online")
	p.must(a.OK && a.Items == 5, "there again", a)
	a = p.json(pgtest.NewDatabase(t), "copy", "--from", "online", "--stdin")
	p.must(a.OK && a.Items == 0, "from an empty database", a)

	// Without the copy, everything is handed on to the web server.
	if cfg, err = config.Load(p.home); err != nil {
		t.Fatal(err)
	}
	cfg.Sync = "off"
	if err := cfg.Save(p.home); err != nil {
		t.Fatal(err)
	}
	_, ok = p.run("", "server", "restart")
	p.must(ok, "restart", nil)
	add("handed on")
	p.must(strings.Contains(titles(), "handed on") && here("handed on"), "without the copy", titles())
	line.SetOff(true)
	_, ok = p.run("", "add", "lost")
	p.must(!ok, "add without the copy and a connection", nil)
	s = p.status()
	p.must(s.Running && strings.Contains(s.Problem, "Can’t reach the web server"), "status", s)
	a = p.json("", "config", "set", "database", "local")
	p.must(a.OK && a.Items == 5, "leave a server that is gone", a)
}

// list is what the apps get to see.
func (p *program) list() (body string, ok bool) {
	p.t.Helper()
	cfg, err := config.Load(p.home)
	if err != nil {
		p.t.Fatal(err)
	}
	q, _ := http.NewRequest("GET", cfg.LocalURL()+"/api/v1/items", nil)
	q.Header.Set("Authorization", "Bearer "+cfg.Token)
	res, err := http.DefaultClient.Do(q)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return string(b), res.StatusCode == http.StatusOK
}
