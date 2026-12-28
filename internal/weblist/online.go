package weblist

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/replica"
	"github.com/niranjangirhe/fetchup/internal/store"
)

// List is a list on a web server, for the copy of it on this computer. It
// implements replica.Online: the server answers from its database what a
// copy of a list in a database asks that itself.
type List struct {
	base *url.URL
	key  string
	from string // names this computer; see core.Service.Take
	use  use
}

// New returns the list at an address that Address made. It doesn't connect.
func New(address string) (*List, error) {
	base, key, err := Split(address)
	if err != nil {
		return nil, err
	}
	return &List{base: base, key: key, from: rand.Text(), use: use{wake: make(chan struct{}, 1)}}, nil
}

// FromHeader names the computer that sends a change, and SchemaHeader the
// version of the tables it knows.
const (
	FromHeader   = "X-Fetchup-From"
	SchemaHeader = "X-Fetchup-Schema"
)

// Line is one line of a long answer. The last one is named end: without it
// the answer was cut short.
type Line struct {
	Name string          `json:"n"`
	Data json.RawMessage `json:"d,omitempty"`
}

const (
	LineEnd   = "end"
	LineError = "error" // Data is a Refusal
)

// RowsRequest asks for single rows; see replica.Online.
type RowsRequest struct {
	Table string            `json:"table"`
	Keys  []json.RawMessage `json:"keys"`
}

// Refusal is an error of the list itself, not of the connection, in a form
// that becomes the same error on the other side.
type Refusal struct {
	Kind    string `json:"kind"` // not_found, id_taken, invalid, newer, database or other
	ID      string `json:"id,omitempty"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
	State   string `json:"state,omitempty"` // Postgres's code
}

// Refuse describes err.
func Refuse(err error) Refusal {
	var taken *core.ErrIDTaken
	var refused *core.ValidationError
	var pe *pgconn.PgError
	r := Refusal{Kind: "other", Message: err.Error()}
	switch {
	case errors.As(err, &taken):
		r.Kind, r.ID = "id_taken", taken.ID
	case errors.Is(err, core.ErrNotFound):
		r.Kind = "not_found"
	case errors.As(err, &refused):
		r.Kind, r.Field, r.Message = "invalid", refused.Field, refused.Message
	case errors.Is(err, store.ErrNewerSchema):
		r.Kind = "newer"
	case errors.As(err, &pe) && !store.IsUnavailable(err):
		r.Kind, r.State, r.Message = "database", pe.Code, pe.Message
	}
	return r
}

// said has the words of the other side, and is one of our errors.
type said struct {
	message string
	is      error
}

func (e *said) Error() string { return e.message }
func (e *said) Unwrap() error { return e.is }

func (l *List) err(r Refusal) error {
	switch r.Kind {
	case "id_taken":
		return &core.ErrIDTaken{ID: r.ID}
	case "not_found":
		return &said{r.Message, core.ErrNotFound}
	case "invalid":
		return &core.ValidationError{Field: r.Field, Message: r.Message}
	case "newer":
		return store.ErrNewerSchema
	case "database":
		return &pgconn.PgError{Code: r.State, Message: r.Message, Severity: "ERROR"}
	}
	// The server can't reach its database, for example.
	return store.NewProblem("no_answer", "The web server at "+l.base.Host+" can’t open its list right now.", fmt.Errorf("%s: %w", r.Message, io.ErrUnexpectedEOF))
}

// ask makes a request to /api/v1/list… whose answer has the status 200.
func (l *List) ask(ctx context.Context, method, path string, in any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, l.base.String()+"/api/v1/"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+l.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(FromHeader, l.from)
	req.Header.Set(SchemaHeader, strconv.Itoa(store.LatestVersion()))
	resp, err := client.Do(req)
	if err != nil {
		return nil, NoAnswer(l.base.Host, err)
	}
	if resp.StatusCode == http.StatusOK {
		l.use.note()
		return resp, nil
	}
	defer resp.Body.Close()
	var e struct {
		Error struct {
			Code    string   `json:"code"`
			Message string   `json:"message"`
			Refusal *Refusal `json:"refusal"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&e)
	switch {
	case e.Error.Refusal != nil:
		l.use.note()
		return nil, l.err(*e.Error.Refusal)
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, store.NewProblem("wrong_password", "The web server at "+l.base.Host+" doesn’t accept the access key any more. Enter the new one in Settings, under Your list.", errors.New(resp.Status))
	case resp.StatusCode == http.StatusNotFound && e.Error.Code == "not_found":
		return nil, tooOld(l.base.Host)
	case e.Error.Message != "" && resp.StatusCode != http.StatusServiceUnavailable:
		return nil, store.NewProblem(e.Error.Code, "The web server at "+l.base.Host+" answered: "+e.Error.Message, errors.New(resp.Status))
	}
	// The host answers for a server that is starting or has stopped, or the
	// server can't open its database.
	return nil, store.NewProblem("no_answer", "The web server at "+l.base.Host+" isn’t ready. If it was asleep, it needs about a minute.",
		fmt.Errorf("%s %s: %w", resp.Status, e.Error.Message, io.ErrUnexpectedEOF))
}

// lines reads a long answer.
func (l *List) lines(ctx context.Context, path string, in any, alive func(), line func(name string, data []byte) error) error {
	resp, err := l.ask(ctx, http.MethodPost, path, in)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	alive()
	dec := json.NewDecoder(bufio.NewReaderSize(resp.Body, 1<<16))
	for {
		var got Line
		if err := dec.Decode(&got); err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return NoAnswer(l.base.Host, fmt.Errorf("the answer broke off: %w", err))
		}
		alive()
		switch got.Name {
		case LineEnd:
			l.use.note()
			return nil
		case LineError:
			var r Refusal
			if err := json.Unmarshal(got.Data, &r); err != nil {
				return err
			}
			return l.err(r)
		}
		if err := line(got.Name, got.Data); err != nil {
			return err
		}
	}
}

// Changes implements replica.Online.
func (l *List) Changes(ctx context.Context, q replica.Question, alive func(), row func(name string, data []byte) error) error {
	return l.lines(ctx, "list/changes", q, alive, row)
}

// Rows implements replica.Online.
func (l *List) Rows(ctx context.Context, table string, keys []json.RawMessage, alive func()) (rows []json.RawMessage, err error) {
	err = l.lines(ctx, "list/rows", RowsRequest{table, keys}, alive, func(_ string, data []byte) error {
		rows = append(rows, data)
		return nil
	})
	return rows, err
}

// Send implements replica.Online. The server makes the change itself.
func (l *List) Send(ctx context.Context, op *core.Op, alive func(), _ replica.Make) error {
	resp, err := l.ask(ctx, http.MethodPost, "list/changes/send", op)
	if err != nil {
		return err
	}
	alive()
	return resp.Body.Close()
}

// Newer implements replica.Online.
func (l *List) Newer(ctx context.Context) bool {
	info, err := l.info(ctx)
	return err == nil && info.Schema > store.LatestVersion()
}

func (l *List) info(ctx context.Context) (info core.ListInfo, err error) {
	resp, err := l.ask(ctx, http.MethodGet, "list", nil)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return info, NoAnswer(l.base.Host, fmt.Errorf("the answer broke off: %w", err))
	}
	return info, nil
}

// Explain implements replica.Online.
func (l *List) Explain(err error) *store.Problem {
	if errors.Is(err, context.DeadlineExceeded) && store.AsProblem(err) == nil {
		return store.NewProblem("no_answer", "The web server at "+l.base.Host+" hasn’t answered yet. If it was asleep, it needs about a minute.", err)
	}
	return store.Explain(err, "")
}

// ---------- hearing of changes ----------

// use remembers when the server last answered.
type use struct {
	mu   sync.Mutex
	last time.Time
	wake chan struct{} // holds one token if it did since the last look
}

func (u *use) note() {
	u.mu.Lock()
	u.last = time.Now().Round(0) // by the clock on the wall: the other one stops while a Mac sleeps
	u.mu.Unlock()
	select {
	case u.wake <- struct{}{}:
	default:
	}
}

func (u *use) within(d time.Duration) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	ago := time.Since(u.last)
	return ago >= 0 && ago < d
}

var ( // tests shorten these
	// While answers are this recent, the server can't have gone to sleep.
	listenRecent = time.Minute
	// The server says something every 25 seconds (api.events). After this
	// long without a word the connection is dead.
	listenSilence = time.Minute
	listenMinWait = time.Second
	listenMaxWait = time.Minute
)

// Listen calls changed for every change that another computer or the web
// page makes, until stop is called; see core.Service.SyncWith.
//
// A free host stops a server that nobody uses, and connecting would start it
// again and use up the free hours. So after losing the connection Listen
// waits until something else has asked the server anyway, as store.DB.Listen
// does for a database that sleeps.
func (l *List) Listen(log *slog.Logger) func(connected func(), changed func(core.Event)) (stop func()) {
	return func(connected func(), changed func(core.Event)) (stop func()) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			wait := listenMinWait
			for {
				began := time.Now()
				err := l.listen(ctx, connected, changed)
				if ctx.Err() != nil {
					return
				}
				log.Debug("live changes from the web server paused", "err", err)
				if time.Since(began) > listenMaxWait {
					wait = listenMinWait
				}
				awake := l.use.within(listenRecent)
				select {
				case <-l.use.wake:
				default:
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(wait):
				}
				wait = min(wait*2, listenMaxWait)
				if awake {
					continue
				}
				select {
				case <-ctx.Done():
					return
				case <-l.use.wake:
				}
			}
		}()
		return func() { cancel(); <-done }
	}
}

// listen holds one event stream until it ends.
func (l *List) listen(ctx context.Context, connected func(), changed func(core.Event)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	silence := time.AfterFunc(listenSilence, cancel)
	defer silence.Stop()
	resp, err := l.ask(ctx, http.MethodGet, "events", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	connected()
	lines := bufio.NewScanner(resp.Body)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		silence.Reset(listenSilence)
		data, ok := strings.CutPrefix(lines.Text(), "data: ")
		if !ok {
			continue
		}
		var e core.Event
		if json.Unmarshal([]byte(data), &e) != nil || e.Type == "" {
			e = core.Event{Type: core.EventListChanged, At: time.Now()} // from a newer version
		}
		if e.From != l.from && e.Type != core.EventSyncChanged {
			changed(e)
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return io.EOF
}
