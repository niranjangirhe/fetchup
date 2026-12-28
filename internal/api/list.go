package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/replica"
	"github.com/niranjangirhe/fetchup/internal/store"
	"github.com/niranjangirhe/fetchup/internal/weblist"
)

// What a computer that uses the list on this server asks: to copy a list
// once, and to keep a copy of it (internal/weblist, internal/replica).

// maxImport is the size of a list that is copied to this server. Lists are
// text; this is far more than a person writes, and still fits in memory.
const maxImport = 64 << 20

func (a *api) listInfo(w http.ResponseWriter, r *http.Request) {
	info, err := a.svc.Info(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (a *api) exportList(w http.ResponseWriter, r *http.Request) {
	l, err := a.svc.Export(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// importList adds what this list doesn't have; ?dry_run=true only counts.
func (a *api) importList(w http.ResponseWriter, r *http.Request) {
	var l core.List
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxImport)).Decode(&l); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_json", "", "the list to copy can't be read: "+err.Error())
		return
	}
	res, err := a.svc.Import(r.Context(), &l, r.URL.Query().Get("dry_run") == "true")
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// online is the list, as copies of it know it.
func (a *api) online() *replica.Database { return replica.NewDatabase(a.svc.Database(), "") }

// sameSchema refuses computers that store to-dos in another way than this
// server: their changes would lose something here, or ours there.
func sameSchema(w http.ResponseWriter, r *http.Request) bool {
	theirs, err := strconv.Atoi(r.Header.Get(weblist.SchemaHeader))
	switch ours := store.LatestVersion(); {
	case err != nil:
		writeErr(w, http.StatusBadRequest, "invalid", weblist.SchemaHeader, "is missing")
	case theirs > ours:
		writeErr(w, http.StatusNotFound, "not_found", "", "this server runs an older version of Fetchup")
	case theirs < ours:
		refuse(w, store.ErrNewerSchema)
	default:
		return true
	}
	return false
}

func refuse(w http.ResponseWriter, err error) {
	type body struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Refusal weblist.Refusal `json:"refusal"`
	}
	writeJSON(w, http.StatusConflict, map[string]body{"error": {"refused", err.Error(), weblist.Refuse(err)}})
}

func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxImport)).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_json", "", "request body is not valid JSON for this route: "+err.Error())
		return false
	}
	return true
}

// lines writes a long answer line by line. An error after the first line
// becomes a line of its own.
type lines struct {
	w     http.ResponseWriter
	enc   *json.Encoder
	since int // bytes that weren't flushed
}

func newLines(w http.ResponseWriter) *lines {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return &lines{w: w, enc: enc}
}

func (l *lines) add(name string, data []byte) error {
	err := l.enc.Encode(weblist.Line{Name: name, Data: data})
	if l.since += len(data); l.since > 64<<10 {
		l.since = 0
		_ = http.NewResponseController(l.w).Flush()
	}
	return err
}

func (l *lines) end(err error) {
	if err == nil {
		_ = l.add(weblist.LineEnd, nil)
		return
	}
	b, _ := json.Marshal(weblist.Refuse(err))
	_ = l.add(weblist.LineError, b)
}

func (a *api) listChanges(w http.ResponseWriter, r *http.Request) {
	var q replica.Question
	if !sameSchema(w, r) || !readBody(w, r, &q) {
		return
	}
	l := newLines(w)
	l.end(a.logged(a.online().Changes(r.Context(), q, func() {}, l.add)))
}

func (a *api) listRows(w http.ResponseWriter, r *http.Request) {
	var q weblist.RowsRequest
	if !sameSchema(w, r) || !readBody(w, r, &q) {
		return
	}
	l := newLines(w)
	rows, err := a.online().Rows(r.Context(), q.Table, q.Keys, func() {})
	for _, row := range rows {
		if err == nil {
			err = l.add(q.Table, row)
		}
	}
	l.end(a.logged(err))
}

// takeChange makes a change that was made in a copy.
func (a *api) takeChange(w http.ResponseWriter, r *http.Request) {
	var op core.Op
	if !sameSchema(w, r) || !readBody(w, r, &op) {
		return
	}
	if op.ID == "" || op.Do == "" {
		writeErr(w, http.StatusBadRequest, "invalid", "id", "is required")
		return
	}
	err := a.svc.Take(r.Header.Get(weblist.FromHeader), func(make replica.Make) error {
		return a.online().Send(r.Context(), &op, func() {}, make)
	})
	if err != nil {
		var refused *core.ValidationError
		if !errors.Is(err, core.ErrNotFound) && !errors.As(err, &refused) {
			_ = a.logged(err)
		}
		refuse(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *api) logged(err error) error {
	if err != nil {
		a.log.Error("a copy of the list", "err", err)
	}
	return err
}
