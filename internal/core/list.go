package core

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/niranjangirhe/fetchup/internal/store"
)

// ListInfo says how big the list is.
type ListInfo struct {
	Schema int `json:"schema"` // the version of its tables
	Items  int `json:"items"`
}

// Info counts the items, finished ones too.
func (s *Service) Info(ctx context.Context) (*ListInfo, error) {
	info := &ListInfo{}
	err := s.db.Snapshot(ctx, func(q querier) error {
		return q.QueryRowContext(ctx, `SELECT (SELECT version FROM todo_for_ai.schema_version), (SELECT count(*) FROM todo_for_ai.items)`).Scan(&info.Schema, &info.Items)
	})
	return info, err
}

// List is a whole list as data, to copy it to or from a server that only
// lets itself be reached over HTTP.
type List struct {
	Schema   int                  `json:"schema"` // the version of the rows
	Projects []Project            `json:"projects"`
	Contents map[string]string    `json:"contents"` // contentsOf all items
	Rows     map[string][]jsonRow `json:"rows"`     // by table, in the order to copy them
}

// ErrOtherVersion means that two lists store to-dos differently.
var ErrOtherVersion = errors.New("the two lists were made by different versions of Fetchup; update the app and the server to the same one, then try again")

// ExportList reads all of db.
func ExportList(ctx context.Context, db *store.DB) (*List, error) {
	l := &List{Schema: store.LatestVersion(), Rows: map[string][]jsonRow{}}
	err := db.Snapshot(ctx, func(q querier) error {
		from := dbSource{q}
		ids, err := from.ids(ctx)
		if err != nil {
			return err
		}
		if l.Projects, err = from.projects(ctx); err != nil {
			return err
		}
		if l.Contents, err = from.contents(ctx, nil); err != nil {
			return err
		}
		for table := range copySQL {
			if table == "index" {
				continue // follows from the others
			}
			if err := from.each(ctx, table, append([]string{}, ids...), func(rows []jsonRow) error {
				l.Rows[table] = append(l.Rows[table], rows...)
				return nil
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return l, nil
}

// ImportList adds the items of l that dst doesn't have, like CopyList. dst
// may be nil for a dry run on a list that doesn't exist yet.
func ImportList(ctx context.Context, l *List, dst *store.DB, dryRun bool) (*CopyResult, error) {
	if l.Schema != store.LatestVersion() {
		return nil, ErrOtherVersion
	}
	res := &CopyResult{}
	from, err := newListSource(l)
	if err != nil {
		return nil, err
	}
	if dst == nil {
		if !dryRun {
			return nil, errors.New("there is no list to copy to")
		}
		c := copier{from: from, res: res, dryRun: true, used: map[string]bool{}}
		return res, c.run(ctx)
	}
	err = dst.Write(ctx, func(to querier) error { return copyInto(ctx, from, to, res, dryRun) })
	if err != nil && !errors.Is(err, errDryRun) {
		return nil, err
	}
	return res, nil
}

// Export is ExportList of this list.
func (s *Service) Export(ctx context.Context) (*List, error) { return ExportList(ctx, s.db) }

// Import is ImportList into this list.
func (s *Service) Import(ctx context.Context, l *List, dryRun bool) (*CopyResult, error) {
	return ImportList(ctx, l, s.db, dryRun)
}

// listSource copies from a List.
type listSource struct {
	l     *List
	items []string
	index map[string]jsonRow // the texts to search, by item
}

func text(r jsonRow, column string) (string, error) {
	var s string
	if len(r[column]) == 0 {
		return "", errors.New("the list to copy isn't complete: " + column + " is missing")
	}
	err := json.Unmarshal(r[column], &s)
	return s, err
}

func newListSource(l *List) (*listSource, error) {
	s := &listSource{l: l, index: map[string]jsonRow{}}
	current := map[string]string{} // item → its context version, as JSON
	for _, r := range l.Rows["items"] {
		id, err := text(r, "id")
		if err != nil {
			return nil, err
		}
		s.items = append(s.items, id)
		s.index[id] = jsonRow{"id": r["id"], "title": r["title"], "summary": r["summary"], "notes": r["notes"], "body": json.RawMessage(`""`)}
		current[id] = string(r["context_version"])
	}
	for _, r := range l.Rows["context_versions"] {
		id, err := text(r, "item_id")
		if err != nil {
			return nil, err
		}
		if to := s.index[id]; to != nil && string(r["version"]) == current[id] {
			to["body"] = r["body"]
		}
	}
	return s, nil
}

func (s *listSource) ids(context.Context) ([]string, error) { return s.items, nil }

func (s *listSource) contents(context.Context, []string) (map[string]string, error) {
	return s.l.Contents, nil
}

func (s *listSource) projects(context.Context) ([]Project, error) { return s.l.Projects, nil }

func (s *listSource) each(_ context.Context, table string, ids []string, fn func([]jsonRow) error) error {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	var rows []jsonRow
	switch table {
	case "index":
		for _, id := range ids {
			rows = append(rows, s.index[id])
		}
	default:
		columns := []string{"item_id"}
		if table == "items" {
			columns = []string{"id"}
		} else if table == "links" {
			columns = []string{"from_id", "to_id"}
		}
		for _, r := range s.l.Rows[table] {
			for _, c := range columns {
				id, err := text(r, c)
				if err != nil {
					return err
				}
				if wanted[id] {
					rows = append(rows, r)
					break
				}
			}
		}
	}
	for part := range slices.Chunk(rows, 100) {
		if err := fn(part); err != nil {
			return err
		}
	}
	return nil
}
