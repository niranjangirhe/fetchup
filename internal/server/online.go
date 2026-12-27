package server

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/niranjangirhe/fetchup/internal/auth"
	"github.com/niranjangirhe/fetchup/internal/webui"
)

// A server on the internet differs from one on the user's computer:
//   - people sign in with the access key on a page, as there is no app or
//     `todo open` that could make a one-time link for it;
//   - pages lead there while the browser isn't signed in;
//   - what is wrong with the database is only in its log, because the
//     message can name the database and anyone can ask;
//   - its cookies need https (auth.Manager.Online).
//
// The key must be long and random (MinOnlineKey), so guessing it is hopeless
// and there is no lockout that a stranger could use against the user.

// MinOnlineKey is the least number of characters of an online server's token.
const MinOnlineKey = 32

// wrongKeyDelay slows down guessing; a variable for tests.
var wrongKeyDelay = time.Second

func (opt Options) publicProblem(problem string) string {
	if opt.Online && problem != "" {
		return "the database can't be opened; the log of this server says why"
	}
	return problem
}

// icons are Fetchup's, for apps that show the server in a list. They fetch
// them from the internet, so a server on the user's computer has none.
func (opt Options) icons() []mcp.Icon {
	if !opt.Online {
		return nil
	}
	base := strings.TrimRight(opt.BaseURL, "/")
	return []mcp.Icon{
		{Source: base + "/favicon.png", MIMEType: "image/png", Sizes: []string{"256x256"}},
		{Source: base + "/favicon.svg", MIMEType: "image/svg+xml", Sizes: []string{"any"}},
	}
}

// onlineHeaders tells browsers to always use https, and search engines to
// stay away.
func onlineHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		next.ServeHTTP(w, r)
	})
}

// addSignIn serves the viewer to browsers that are signed in, and the page
// where they do so.
func addSignIn(mux *http.ServeMux, m *auth.Manager) {
	viewer := webui.Handler()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if isPage(r.URL.Path) && m.Identify(r) == auth.ViaNone {
			to := "/sign-in"
			if next := r.URL.RequestURI(); next != "/" {
				to += "?next=" + url.QueryEscape(next)
			}
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, to, http.StatusSeeOther)
			return
		}
		viewer.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /sign-in", func(w http.ResponseWriter, r *http.Request) {
		next := auth.SafeNext(r.URL.Query().Get("next"))
		if m.Identify(r) != auth.ViaNone {
			http.Redirect(w, r, next, http.StatusSeeOther)
			return
		}
		signInPage(w, http.StatusOK, next, false)
	})
	mux.HandleFunc("POST /sign-in", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		next := auth.SafeNext(r.PostFormValue("next"))
		if !m.CheckKey(strings.TrimSpace(r.PostFormValue("key"))) {
			select {
			case <-time.After(wrongKeyDelay):
			case <-r.Context().Done():
				return
			}
			signInPage(w, http.StatusUnauthorized, next, true)
			return
		}
		http.SetCookie(w, m.SessionCookie())
		http.Redirect(w, r, next, http.StatusSeeOther)
	})
}

// isPage reports whether path is a page of the viewer, not one of its files.
// Those are the same for everyone: the sign-in page uses some, and other
// sites and apps ask for the icons.
func isPage(path string) bool {
	switch path {
	case "/theme.js", "/favicon.svg", "/favicon.ico", "/favicon.png":
		return false
	}
	return !strings.HasPrefix(path, "/assets/")
}

func signInPage(w http.ResponseWriter, status int, next string, wrong bool) {
	webui.SecurityHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = signInTemplate.Execute(w, map[string]any{"Next": next, "Wrong": wrong})
}

// The colors are those of apps/viewer/src/index.css. The user name is only
// there for password managers.
var signInTemplate = template.Must(template.New("sign-in").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<link rel="icon" type="image/svg+xml" href="/favicon.svg">
<title>Sign in · Fetchup</title>
<script src="/theme.js"></script>
<style>
:root { color-scheme: light; --paper: #fbf8f1; --field: #ffffff; --ink: #26231f; --ink-2: #67625b; --ring: #8b857b; --green: #26744a; --on-green: #ffffff; --red: #a63b28; --focus: #2b7cd0 }
:root[data-theme=dark] { color-scheme: dark; --paper: #1b1a17; --field: #25231f; --ink: #f4efe5; --ink-2: #bab3a7; --ring: #969083; --green: #86d3a6; --on-green: #10291b; --red: #f0a090; --focus: #4a9be8 }
* { box-sizing: border-box }
body { margin: 0; background: var(--paper); color: var(--ink); font: 16px/1.5 -apple-system, "Segoe UI", system-ui, sans-serif }
main { max-width: 24rem; margin: 16vh auto 0; padding: 0 1.25rem 2rem }
h1 { font-size: 1.5rem; line-height: 1.25; margin: 0 0 1.25rem }
label { display: block; font-weight: 600; margin-bottom: .375rem }
input, button { width: 100%; min-height: 2.75rem; border-radius: .5rem; font: inherit }
input { padding: 0 .75rem; border: 1px solid var(--ring); background: var(--field); color: inherit }
button { margin-top: 1rem; border: 0; background: var(--green); color: var(--on-green); font-weight: 600; cursor: pointer }
:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px }
p { margin: .5rem 0 0; color: var(--ink-2); font-size: .875rem }
.wrong { color: var(--red) }
[hidden] { display: none }
</style>
</head>
<body>
<main>
<h1>Sign in to your list</h1>
<form method="post" action="/sign-in">
<input type="hidden" name="next" value="{{.Next}}">
<input type="text" name="username" value="fetchup" autocomplete="username" hidden>
<label for="key">Access key</label>
<input id="key" name="key" type="password" autocomplete="current-password" required autofocus aria-describedby="{{if .Wrong}}wrong {{end}}help"{{if .Wrong}} aria-invalid="true"{{end}}>
{{if .Wrong}}<p class="wrong" id="wrong" role="alert">That isn’t the access key. Copy all of it and try again.</p>
{{end}}<p id="help">It’s <code>FETCHUP_KEY</code> in the settings of the server that runs this page. This browser stays signed in for 30 days.</p>
<button type="submit">Sign in</button>
</form>
</main>
</body>
</html>
`))
