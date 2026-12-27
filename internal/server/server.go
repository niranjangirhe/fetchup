// Package server is the HTTP server:
//
//	/health    is it running, which version (no auth)
//	/mcp       MCP over Streamable HTTP, for agents (token)
//	/api/v1/…  REST API, for the viewer, CLI and apps (token or browser session)
//	/auth      swaps a one-time link for a browser session
//	/          the web viewer
//
// It runs on the user's computer, or on the internet (Options.Online), where
// a page to sign in replaces the one-time links; see online.go.
//
// Security, even on localhost (any program or web page on the computer can
// reach 127.0.0.1):
//   - every API and MCP request needs the access token (or, for the API, a
//     browser session from a one-time link);
//   - requests whose Host isn't this server are rejected (DNS rebinding);
//   - cross-origin browser requests are rejected.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/niranjangirhe/fetchup/internal/api"
	"github.com/niranjangirhe/fetchup/internal/auth"
	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/localserver"
	"github.com/niranjangirhe/fetchup/internal/mcpserver"
	"github.com/niranjangirhe/fetchup/internal/webui"
)

// Options configure the handler.
type Options struct {
	Token    string
	Version  string
	UserName string // author for changes made by a person
	BaseURL  string // how browsers reach this server (for sign-in links)
	Shutdown func() // stops the server; lets a newer binary replace it
	Logger   *slog.Logger

	// Problem says why the open database can't be reached at the moment,
	// with the technical message; empty while it works. May be nil.
	Problem func() (problem, detail string)

	Sync api.Sync // the exchange with the online list, if there is one

	Agents func() []string // names of the connected agents; may be nil

	// Online is for a server on the internet instead of on the user's
	// computer (see online.go). BaseURL is then its public https address.
	Online bool
}

// Handler builds the HTTP handler.
func Handler(svc *core.Service, opt Options) (http.Handler, error) {
	if len(opt.Token) < 16 {
		return nil, errors.New("access token is missing or too short")
	}
	log := opt.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	mcpSrv := mcpserver.New(svc, opt.Version, opt.icons()...)
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return mcpSrv },
		&mcp.StreamableHTTPOptions{
			// No sessions: a server restart never breaks a connected agent,
			// and the newest protocol (2026-07-28) needs this.
			Stateless:                    true,
			JSONResponse:                 true,
			PropagateRequestCancellation: true,
			MaxRequestBodyBytes:          2 << 20,
			// A host's proxy may connect from the same machine, for requests
			// that name the public address. See checkHost for the other case.
			DisableLocalhostProtection: opt.Online,
		})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		var problem, detail string
		if opt.Problem != nil {
			problem, detail = opt.Problem()
		}
		opt.writeHealth(w, problem, detail)
	})
	authm := auth.New(opt.Token)
	authm.Online = opt.Online
	mux.Handle("/mcp", authm.Require(false, mcpHandler))
	apiHandler := api.Handler(svc, api.Options{
		Auth: authm, UserName: opt.UserName, BaseURL: opt.BaseURL, Shutdown: opt.Shutdown, Logger: log, Sync: opt.Sync, Agents: opt.Agents,
	})
	mux.Handle("/api/", apiHandler)
	mux.Handle("GET /auth", apiHandler)
	if opt.Online {
		addSignIn(mux, authm)
	} else {
		mux.Handle("/", webui.Handler())
	}

	h := opt.protect(mux)
	h = logRequests(log, h)
	return h, nil
}

// protect refuses requests that other web pages send.
func (opt Options) protect(h http.Handler) http.Handler {
	crossOrigin := http.NewCrossOriginProtection()
	if opt.Online {
		// Agents that run on a website, such as Claude's connectors, name it
		// as the origin. /mcp takes only the token, never a browser's
		// cookie, so a web page gains nothing from the browser it is in.
		crossOrigin.AddInsecureBypassPattern("/mcp")
		return onlineHeaders(crossOrigin.Handler(h))
	}
	return checkHost(crossOrigin.Handler(h))
}

// checkHost rejects requests that reached a loopback address but name some
// other host: that is how a web page attacks a local server through DNS
// rebinding.
func checkHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
		if ok && isLoopbackAddr(local.String()) && !isLoopbackHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isLoopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		level := slog.LevelDebug
		if sw.status >= 400 {
			level = slog.LevelWarn
		}
		log.Log(r.Context(), level, "request",
			"method", r.Method, "path", r.URL.Path, "status", sw.status,
			"ms", time.Since(start).Milliseconds(), "agent", r.Header.Get(mcpserver.AgentHeader))
	})
}

// ErrAlreadyRunning means our own server is already listening on the address.
var ErrAlreadyRunning = errors.New("Fetchup server is already running")

// Listen takes addr. If another copy of this server has it, Listen returns
// ErrAlreadyRunning; if something else does, a clear error.
func Listen(ctx context.Context, addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if _, perr := localserver.Probe(ctx, "http://"+addr); perr == nil {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("can't listen on %s (another program may be using the port; change `port` in config.toml): %w", addr, err)
	}
	return ln, nil
}

// Serve serves on ln until ctx is cancelled, then shuts down gracefully.
func Serve(ctx context.Context, ln net.Listener, h http.Handler, log *slog.Logger) error {
	// Cancelling this context on shutdown ends long-lived requests (live
	// event streams), so shutdown doesn't wait for them.
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
	}
	srv.RegisterOnShutdown(cancelBase)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	if log != nil {
		log.Info("server listening", "addr", ln.Addr().String())
	}
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
}
