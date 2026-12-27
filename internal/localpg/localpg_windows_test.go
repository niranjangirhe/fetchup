package localpg_test

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// When only the main process is killed, one of the others can go on. It
// keeps the log and the port open, which on Windows stops a new Postgres from
// starting. Here that is a session with a long query; an autovacuum launcher
// that had only just begun does it for good.
func TestRecoversFromOrphans(t *testing.T) {
	for _, test := range []struct {
		name string
		back func(t *testing.T, home string) // after the kill
	}{
		{"restarted by the same server", nil},
		{"closed, then started", func(t *testing.T, home string) { must(t, start(t, home), "SELECT 'up'", "up") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := newHome(t)
			s := start(t, home)
			db, err := sql.Open("pgx", s.Address())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ended := make(chan struct{})
			go func() {
				defer close(ended)
				// It never waits for anything, so it doesn't notice.
				_, _ = db.ExecContext(ctx, "SELECT count(*) FROM generate_series(1, 1000000) a, generate_series(1, 1000000) b")
			}()
			defer func() { cancel(); <-ended }()
			for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				if n, err := query(s, "SELECT count(*)::text FROM pg_stat_activity WHERE state = 'active' AND query LIKE 'SELECT count(*) FROM generate_series%'"); err == nil && n == "1" {
					break
				} else if time.Now().After(deadline) {
					t.Fatalf("the long query doesn't run: %q %v", n, err)
				}
			}

			kill(t, pid(t, home))
			if test.back != nil {
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				test.back(t, home)
				return
			}
			for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
				if got, err := query(s, "SELECT 'up'"); err == nil && got == "up" {
					break
				} else if time.Now().After(deadline) {
					t.Fatalf("not back after being killed: %q %v", got, err)
				}
			}
		})
	}
}
