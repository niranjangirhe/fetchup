package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/niranjangirhe/fetchup/internal/api"
	"github.com/niranjangirhe/fetchup/internal/auth"
	"github.com/niranjangirhe/fetchup/internal/localserver"
	"github.com/niranjangirhe/fetchup/internal/webui"
)

// answerWait is how long the web server may take to answer. A sleeping one
// needs up to a minute; agents give up after 60 seconds (internal/bridge).
var answerWait = 55 * time.Second

// Relay is the server on the user's computer as long as the copy of a list
// on a web server (`todo online` on a host) isn't complete, or if there is
// none: it hands every request for the list on to that server, with its
// access key. Agents, the apps and `todo` talk to this one as always, so
// nothing else has to know where the list is, and the key stays in
// config.toml.
//
// What is about this computer is answered here: signing in, which agents are
// connected, how syncing goes, and stopping the server.
type Relay struct {
	http.Handler
	stop context.CancelFunc
	busy sync.WaitGroup
}

// Close ends the requests that are being handed on, and waits for them. The
// event streams end too, so that whoever listens connects again.
func (r *Relay) Close() {
	r.stop()
	r.busy.Wait()
}

// NewRelay returns a Relay to the server at to.
func NewRelay(to *url.URL, key string, opt Options) (*Relay, error) {
	if len(opt.Token) < 16 {
		return nil, errors.New("access token is missing or too short")
	}
	log := opt.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	r := &relay{to: to, log: log}
	r.proxy = &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(to)
			h := p.Out.Header
			if auth.ViaFrom(p.In.Context()) != auth.ViaToken || h.Get(api.AuthorHeader) == "" {
				// There, "the person" has the name in that server's settings.
				h.Set(api.AuthorHeader, "human:"+opt.UserName)
			}
			h.Set("Authorization", "Bearer "+key)
			// Checked here already, and about this server.
			for _, n := range []string{"Cookie", "Origin", "Referer", "Sec-Fetch-Site", "Sec-Fetch-Mode", "Sec-Fetch-Dest", "Sec-Fetch-User"} {
				h.Del(n)
			}
		},
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: answerWait,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConnsPerHost:   8,
			ForceAttemptHTTP2:     true,
		},
		FlushInterval:  -1, // the event stream
		ModifyResponse: r.check,
		ErrorHandler:   r.failed,
		ErrorLog:       slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	ctx, stop := context.WithCancel(context.Background())
	out := &Relay{stop: stop}
	hand := http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		out.busy.Add(1)
		defer out.busy.Done()
		if q.Method == http.MethodGet { // a change is finished
			qctx, end := context.WithCancel(q.Context())
			defer end()
			defer context.AfterFunc(ctx, end)()
			q = q.WithContext(qctx)
		}
		r.proxy.ServeHTTP(w, q)
	})

	authm := auth.New(opt.Token)
	here := api.Handler(nil, api.Options{
		Auth: authm, UserName: opt.UserName, BaseURL: opt.BaseURL, Shutdown: opt.Shutdown, Logger: log, Agents: opt.Agents, Sync: opt.Sync,
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, q *http.Request) {
		problem, detail := r.lost(q.Context())
		opt.writeHealth(w, problem, detail)
	})
	for _, p := range []string{"GET /auth", "/api/v1/auth/", "/api/v1/admin/", "/api/v1/agents", "/api/v1/sync", "/api/v1/sync/"} {
		mux.Handle(p, here)
	}
	mux.Handle("/mcp", authm.Require(false, hand))
	mux.Handle("/api/", authm.Require(true, hand))
	mux.Handle("/", webui.Handler())
	out.Handler = logRequests(log, opt.protect(mux))
	return out, nil
}

type relay struct {
	to    *url.URL
	proxy *httputil.ReverseProxy
	log   *slog.Logger

	mu      sync.Mutex
	problem string // why the last request failed; empty if it didn't
	detail  string
	badKey  bool      // only another key helps
	asked   time.Time // when that was found out
}

func (r *relay) note(problem, detail string, badKey bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.problem, r.detail, r.badKey, r.asked = problem, detail, badKey, time.Now()
}

// errRefused is an answer that isn't one from the list.
type errRefused struct {
	message, detail string
	badKey          bool
}

func (e *errRefused) Error() string { return e.message }

// check looks at each answer of the web server. An error that is about the
// connection between the servers must not reach the client as its own: a 401
// would tell it that its token is wrong.
func (r *relay) check(resp *http.Response) error {
	for _, n := range []string{"Set-Cookie", "Strict-Transport-Security", "X-Robots-Tag", "Alt-Svc"} {
		resp.Header.Del(n)
	}
	json := strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json")
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return &errRefused{"The web server at " + r.to.Host + " doesn’t accept the access key any more. Enter the new one in Settings, under Your list.", resp.Status, true}
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return &errRefused{"There is no Fetchup server at " + r.to.Host + " any more.", resp.Status, false}
	case resp.StatusCode == http.StatusForbidden && !json:
		return &errRefused{"The web server at " + r.to.Host + " refused the request.", resp.Status, false}
	case resp.StatusCode >= 500 && !json:
		// The host answers for a server that is starting or has stopped.
		return &errRefused{"The web server at " + r.to.Host + " isn’t ready. If it was asleep, it needs about a minute.", resp.Status, false}
	case resp.StatusCode == http.StatusServiceUnavailable:
		r.note("The web server at "+r.to.Host+" can’t open its list. Its log at your host says why.", resp.Status, false)
	default:
		r.note("", "", false)
	}
	return nil
}

func (r *relay) failed(w http.ResponseWriter, q *http.Request, err error) {
	if q.Context().Err() != nil {
		return // whoever asked is gone
	}
	problem, detail := r.explain(err)
	r.log.Warn("web server", "err", detail)
	var refused *errRefused
	r.note(problem, detail, errors.As(err, &refused) && refused.badKey)
	unavailable(w, q, problem)
}

func (r *relay) explain(err error) (problem, detail string) {
	var refused *errRefused
	var timeout net.Error
	switch {
	case errors.As(err, &refused):
		return refused.message, refused.detail
	case errors.As(err, &timeout) && timeout.Timeout():
		return "The web server at " + r.to.Host + " hasn’t answered yet. If it was asleep, it needs about a minute.", err.Error()
	}
	return "Can’t reach the web server at " + r.to.Host + ". Check your internet connection.", err.Error()
}

// lost is what is wrong at the moment. After a failure it asks again, as
// maybe nobody else does: agents don't when they hear of a problem.
func (r *relay) lost(ctx context.Context) (problem, detail string) {
	r.mu.Lock()
	problem, detail, badKey, asked := r.problem, r.detail, r.badKey, r.asked
	r.mu.Unlock()
	if problem == "" || badKey || time.Since(asked) < 3*time.Second {
		return problem, detail
	}
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond) // less than localserver.Probe waits
	defer cancel()
	if h, err := localserver.Probe(ctx, r.to.String()); err == nil && h.Problem == "" {
		r.note("", "", false)
		return "", ""
	}
	return problem, detail
}
