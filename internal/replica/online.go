package replica

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/store"
)

// Online is the online list that a copy is of: a database (Database), or
// Fetchup's web version on a host, which answers the same questions over
// HTTP from its own database (internal/weblist).
//
// alive is to be called whenever there is a sign of life: an answer may take
// long, but not be silent for long.
type Online interface {
	// Changes returns everything that changed, as rows of changesSQL.
	Changes(ctx context.Context, q Question, alive func(), row func(name string, data []byte) error) error
	// Rows returns the steps or context versions with these keys.
	Rows(ctx context.Context, table string, keys []json.RawMessage, alive func()) ([]json.RawMessage, error)
	// Send makes a change, unless it is there already. Errors besides those
	// of the connection and the database are those of core.Replay. A
	// database makes it with make; a web server knows how itself.
	Send(ctx context.Context, op *core.Op, alive func(), make Make) error
	// Newer reports whether a newer version of Fetchup made the list.
	Newer(ctx context.Context) bool
	// Explain says what an error means for the user; nil for nil.
	Explain(err error) *store.Problem
}

// Make makes a change in a transaction of the online list.
type Make = func(ctx context.Context, tx store.Querier, op *core.Op) error

// Question is what a copy asks for. See changesSQL.
type Question struct {
	List string   `json:"list"` // the id of the list the copy is of
	Last int64    `json:"last"` // the last change it has
	Keys []string `json:"keys"` // the ids of what else to send
	Ops  []string `json:"ops"`  // the changes from its queue that may be online by now
	Step int64    `json:"step"` // the highest progress id it has
}

// Database is an online list in a database.
type Database struct {
	db      *store.DB
	address string
}

// NewDatabase returns the online list in db. address is only used to
// explain errors.
func NewDatabase(db *store.DB, address string) *Database { return &Database{db, address} }

// changesSQL asks for everything that changed, in one statement: that takes
// one round trip and sees one moment. Parameters: the id of the list the
// copy is of, the last change it has, twice, the ids of what else to send
// (see fetchOnce), the changes from our queue that may be online by now, and
// the highest progress id.
//
// The changes start over, from 0, if it is another list by now, such as a
// restored backup, or an earlier state of the same one.
//
// Of a changed to-do nearly all of its history is here already, and that
// never changes. So of old steps and old versions of the context it only
// returns the keys (see missing).
//
// ord puts what others refer to first.
const changesSQL = `
	WITH r AS MATERIALIZED (
	    SELECT list_id, last_change, (SELECT version FROM todo_for_ai.schema_version) AS schema,
	           CASE WHEN list_id = ? AND last_change >= ?::bigint THEN ?::bigint ELSE 0 END AS since
	    FROM todo_for_ai.list_state
	), n AS (
	    SELECT CASE WHEN since = 0 THEN (SELECT count(*) FROM todo_for_ai.items) + (SELECT count(*) FROM todo_for_ai.context_versions)
	        + (SELECT count(*) FROM todo_for_ai.progress) END AS total FROM r
	), c AS MATERIALIZED (
	    SELECT kind, id FROM todo_for_ai.changes WHERE change > (SELECT since FROM r) AND NOT (deleted AND (SELECT since FROM r) = 0)
	    UNION
	    SELECT CASE WHEN id LIKE 'pr\_%' THEN 'project' ELSE 'item' END, id FROM json_array_elements_text(?::json) id
	), ours AS (
	    SELECT json_array_elements_text(?::json) AS id
	), i AS MATERIALIZED (
	    SELECT i.id, i.updated_at, (SELECT since FROM r) = 0 AS whole
	    FROM todo_for_ai.items i JOIN c ON c.kind = 'item' AND c.id = i.id
	)
	SELECT name, data FROM (
	    SELECT 0 AS ord, 'head' AS name, row_to_json(h)::text AS data FROM (SELECT * FROM r, n) h
	    UNION ALL
	    SELECT 1, 'changed', json_build_object('id', c.id)::text FROM c
	    UNION ALL
	    SELECT 1, 'applied', json_build_object('id', o.id)::text FROM todo_for_ai.applied_ops o WHERE o.id IN (SELECT id FROM ours)
	    UNION ALL
	    SELECT 2, 'projects', row_to_json(t)::text FROM todo_for_ai.projects t JOIN c ON c.kind = 'project' AND c.id = t.id
	    UNION ALL
	    SELECT 3, 'items', row_to_json(t)::text FROM todo_for_ai.items t JOIN i ON i.id = t.id
	    UNION ALL
	    SELECT 4, 'context_versions', CASE WHEN i.whole OR t.created_at >= i.updated_at THEN row_to_json(t)
	        ELSE json_build_object('item_id', t.item_id, 'version', t.version, 'created_at', t.created_at, 'sum', md5(t.body)) END::text
	    FROM todo_for_ai.context_versions t JOIN i ON i.id = t.item_id
	    UNION ALL
	    SELECT 5, 'progress', CASE WHEN i.whole OR t.id > ?::bigint THEN row_to_json(t)
	        ELSE json_build_object('id', t.id) END::text
	    FROM todo_for_ai.progress t JOIN i ON i.id = t.item_id
	    UNION ALL
	    SELECT 6, 'tags', row_to_json(t)::text FROM todo_for_ai.tags t JOIN i ON i.id = t.item_id
	    UNION ALL
	    SELECT 7, 'questions', row_to_json(t)::text FROM todo_for_ai.questions t JOIN i ON i.id = t.item_id
	    UNION ALL
	    SELECT 8, 'links', row_to_json(t)::text FROM todo_for_ai.links t
	    WHERE t.from_id IN (SELECT id FROM i) OR t.to_id IN (SELECT id FROM i)
	) x ORDER BY ord, name`

// Changes implements Online.
func (d *Database) Changes(ctx context.Context, q Question, alive func(), row func(name string, data []byte) error) error {
	if err := d.db.Ready(ctx); err != nil {
		return err
	}
	alive()
	rows, err := d.db.Reader().QueryContext(ctx, changesSQL, q.List, q.Last, q.Last, list(q.Keys), list(q.Ops), q.Step)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		alive()
		var name string
		var data []byte
		if err := rows.Scan(&name, &data); err != nil {
			return err
		}
		if err := row(name, data); err != nil {
			return err
		}
	}
	return rows.Err()
}

var rowsSQL = map[string]string{
	"context_versions": `SELECT row_to_json(t)::text FROM todo_for_ai.context_versions t JOIN ` + versionKeys + `
		ON t.item_id = k.item_id AND t.version = k.version AND t.created_at = k.created_at`,
	"progress": `SELECT row_to_json(t)::text FROM todo_for_ai.progress t WHERE t.id IN (SELECT k::bigint FROM json_array_elements_text(?::json) k)`,
}

// Rows implements Online.
func (d *Database) Rows(ctx context.Context, table string, keys []json.RawMessage, alive func()) ([]json.RawMessage, error) {
	query, ok := rowsSQL[table]
	if !ok {
		return nil, fmt.Errorf("there are no single rows of %q", table)
	}
	return texts(ctx, d.db.Reader(), alive, query, list(keys))
}

// Send implements Online.
func (d *Database) Send(ctx context.Context, op *core.Op, alive func(), make Make) error {
	return d.db.Write(ctx, func(tx store.Querier) error {
		tx = watched{tx, alive}
		// An older version could spoil a newer list. It was checked when the
		// connection was made, but another device may have upgraded it since.
		var schema int
		if err := tx.QueryRowContext(ctx, `SELECT version FROM todo_for_ai.schema_version`).Scan(&schema); err != nil {
			return err
		}
		if schema > store.LatestVersion() {
			return store.ErrNewerSchema
		}
		// If the same change is being made right now, over a connection that
		// was given up, this waits until that is over.
		res, err := tx.ExecContext(ctx, `INSERT INTO todo_for_ai.applied_ops (id, at) VALUES (?, now()) ON CONFLICT DO NOTHING`, op.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return make(ctx, tx, op)
	})
}

// Newer implements Online.
func (d *Database) Newer(ctx context.Context) bool {
	var v int
	err := d.db.Reader().QueryRowContext(ctx, `SELECT version FROM todo_for_ai.schema_version`).Scan(&v)
	return err == nil && v > store.LatestVersion()
}

// Explain implements Online.
func (d *Database) Explain(err error) *store.Problem { return store.Explain(err, d.address) }

// watched calls alive after each statement.
type watched struct {
	tx    store.Querier
	alive func()
}

func (w watched) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	defer w.alive()
	return w.tx.ExecContext(ctx, query, args...)
}

func (w watched) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	defer w.alive()
	return w.tx.QueryContext(ctx, query, args...)
}

func (w watched) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	defer w.alive()
	return w.tx.QueryRowContext(ctx, query, args...)
}
