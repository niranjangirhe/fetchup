// Package weblist uses a list on a web server: Fetchup's own web version on a
// host (`todo online`, docs/HOSTING.md).
//
// Its address in config.toml is that of the server with the access key as
// the password, https://:key@host, so an online list has one address, whether
// that is a web server or a database. The key is only ever sent in a header,
// over https, and to that host.
package weblist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/niranjangirhe/fetchup/internal/config"
	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/localserver"
	"github.com/niranjangirhe/fetchup/internal/store"
)

// Is reports whether what a person entered is meant as a web server and not
// as a database: https://…, or a bare host name.
func Is(address string) bool {
	s := strings.TrimSpace(address)
	if scheme, _, ok := strings.Cut(s, "://"); ok {
		scheme = strings.ToLower(scheme)
		return scheme == "https" || scheme == "http"
	}
	host, _, _ := strings.Cut(s, "/")
	return strings.Contains(host, ".") && !strings.ContainsAny(s, " @'\"=")
}

func bad(message string) error { return &store.Problem{Code: "bad_address", Message: message} }

// Address is the full address, key included, of what a person entered. What
// they copied may end in /mcp or be any page of the server. saved is the
// address in use or used before: without a key, its key is taken, but only
// for the same server.
func Address(entered, key, saved string) (string, error) {
	s := strings.TrimSpace(entered)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return "", bad("That isn’t a web address. It starts with https://.")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "https" && !isLoopback(u.Hostname()) {
		return "", bad("The address has to start with https://. Without encryption, others could read your access key on the way.")
	}
	if key = strings.TrimSpace(key); key == "" {
		key, _ = u.User.Password()
	}
	base := &url.URL{Scheme: u.Scheme, Host: strings.ToLower(u.Host)}
	if key == "" {
		if old, oldKey, err := Split(saved); err == nil && old.String() == base.String() {
			key = oldKey
		}
	}
	if key == "" {
		return "", &store.Problem{Code: "no_password", Message: "Enter the access key."}
	}
	base.User = url.UserPassword("", key)
	return base.String(), nil
}

// Split takes the key out of an address that Address made.
func Split(address string) (base *url.URL, key string, err error) {
	if !config.IsWebServer(address) {
		return nil, "", errors.New("not the address of a web server")
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return nil, "", errors.New("the address of the web server isn't valid") // the error itself quotes the key
	}
	key, _ = u.User.Password()
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, key, nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

// client never follows a redirect: the key is for this server only.
var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Free hosts stop a server that nobody uses. The first request starts it,
// which takes up to a minute.
var (
	wakeTime  = 100 * time.Second
	wakePause = 2 * time.Second
)

// WrongKey is the problem of a server that doesn't take the key.
func WrongKey() *store.Problem {
	return &store.Problem{Code: "wrong_password", Message: "That isn’t the access key. Copy it again, all of it."}
}

// NoAnswer is the problem of a server that can't be reached.
func NoAnswer(host string, err error) *store.Problem {
	var dns *net.DNSError
	switch {
	case errors.As(err, &dns):
		return store.NewProblem("host_not_found", "Can’t find "+host+". Check the address and your internet connection.", err)
	case strings.Contains(err.Error(), "x509") || strings.Contains(err.Error(), "tls:"):
		return store.NewProblem("certificate", "The server’s security certificate wasn’t accepted. Check the address.", err)
	}
	return store.NewProblem("no_answer", host+" doesn’t answer. Check your internet connection, and that the server is running.", err)
}

func tooOld(host string) *store.Problem {
	return &store.Problem{Code: "older_version", Message: "The server at " + host + " runs an older version of Fetchup. Update it first: deploy it again at your host."}
}

// Check wakes the server up if it sleeps, and says what list it has. Errors
// are a *store.Problem.
func Check(ctx context.Context, address string) (*store.Report, error) {
	base, _, err := Split(address)
	if err != nil {
		return nil, bad("That isn’t a web address. It starts with https://.")
	}
	h, err := awake(ctx, base)
	if err != nil {
		return nil, err
	}
	if h.Problem != "" {
		return nil, &store.Problem{Code: "server_problem", Detail: h.Problem,
			Message: "The server at " + base.Host + " works, but it can’t open its list. Its log at your host says why."}
	}
	l, err := New(address)
	if err != nil {
		return nil, err
	}
	info, err := l.info(ctx)
	if p := store.AsProblem(err); p != nil && p.Code == "wrong_password" {
		return nil, WrongKey() // just typed in, so not "any more"
	}
	if err != nil {
		return nil, l.Explain(err)
	}
	switch {
	case info.Schema < store.LatestVersion():
		return nil, tooOld(base.Host)
	case info.Schema > store.LatestVersion():
		return nil, l.Explain(store.ErrNewerSchema)
	}
	return &store.Report{Host: base.Hostname(), HasList: true, Items: info.Items}, nil
}

// awake asks until Fetchup answers. While a host starts a server, the host
// itself answers, with an error or a page of its own.
func awake(ctx context.Context, base *url.URL) (*localserver.Health, error) {
	ctx, cancel := context.WithTimeout(ctx, wakeTime)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String()+"/health", nil)
		if err != nil {
			return nil, bad("That isn’t a web address. It starts with https://.")
		}
		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, &store.Problem{Code: "no_answer", Message: base.Host + " took too long to answer. If it was asleep, it may be ready now: try again."}
			}
			return nil, NoAnswer(base.Host, err)
		}
		var h localserver.Health
		jsonErr := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&h)
		resp.Body.Close()
		if jsonErr == nil && h.OK && h.App == localserver.AppName {
			return &h, nil
		}
		if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			return nil, bad("There is no Fetchup server at " + base.Host + ". Check the address.")
		}
		select {
		case <-ctx.Done():
			return nil, &store.Problem{Code: "no_answer", Message: "The server at " + base.Host + " doesn’t start. Its log at your host says why.", Detail: resp.Status}
		case <-time.After(wakePause):
		}
	}
}

// Export reads the whole list.
func Export(ctx context.Context, address string) (*core.List, error) {
	var l core.List
	if err := once(ctx, address, http.MethodGet, "list/export", nil, &l); err != nil {
		return nil, err
	}
	return &l, nil
}

// Import adds the to-dos of l that the list there doesn't have, like
// core.CopyList. With dryRun it only counts.
func Import(ctx context.Context, address string, l *core.List, dryRun bool) (*core.CopyResult, error) {
	path := "list/import"
	if dryRun {
		path += "?dry_run=true"
	}
	var res core.CopyResult
	if err := once(ctx, address, http.MethodPost, path, l, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func once(ctx context.Context, address, method, path string, in, out any) error {
	l, err := New(address)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	resp, err := l.ask(ctx, method, path, in)
	if err != nil {
		return l.Explain(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return NoAnswer(l.base.Host, fmt.Errorf("the answer broke off: %w", err))
	}
	return nil
}
