package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/niranjangirhe/fetchup/internal/api"
	"github.com/niranjangirhe/fetchup/internal/config"
	"github.com/niranjangirhe/fetchup/internal/core"
	"github.com/niranjangirhe/fetchup/internal/localpg"
	"github.com/niranjangirhe/fetchup/internal/replica"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/store"
	"github.com/niranjangirhe/fetchup/internal/weblist"
)

// serveWebList serves a list on a web server from the copy of it on this
// computer. Until that is complete, and if there is none (sync = "off", or
// the local database doesn't work), every request is handed on to the web
// server instead. The returned func waits for the attempt under way and
// closes the copy.
func serveWebList(ctx context.Context, home string, cfg *config.Config, gate *server.Gate, opt server.Options, log *slog.Logger) (closeAll func()) {
	to, key, err := weblist.Split(cfg.DatabaseURL)
	var list *weblist.List
	if err == nil {
		list, err = weblist.New(cfg.DatabaseURL)
	}
	if err != nil {
		gate.Fail("The address of your online list isn’t valid. Enter it again in Settings, under Your list.", err.Error())
		return func() {}
	}
	handOn := func(sync api.Sync) *server.Relay {
		o := opt
		o.Sync = sync
		r, err := server.NewRelay(to, key, o)
		if err != nil {
			gate.Fail(err.Error(), "")
			return nil
		}
		gate.Ready(r)
		return r
	}
	if !cfg.UsesCopy() {
		handOn(api.Sync{})
		return func() {}
	}

	done := make(chan struct{})
	closeCopy := func() {}
	go func() {
		defer close(done)
		copied, stop, err := openWebCopy(ctx, home, cfg, list, log)
		if err != nil {
			if ctx.Err() == nil {
				log.Error("can't keep a copy of the online list on this computer; using the web server directly", "err", err)
				handOn(api.Sync{Problem: noCopyProblem, Detail: err.Error()})
			}
			return
		}
		closeCopy = stop
		svc := core.NewWithOnlyCopy(copied)
		copied.OnStatus(svc.SyncChanged)
		o := opt
		o.Sync = api.Sync{Copy: copied}
		o.Problem = func() (string, string) {
			if p := copied.Lost(); p != nil {
				return lostHere, p.Detail
			}
			return "", ""
		}
		h, err := server.Handler(svc, o)
		if err != nil {
			gate.Fail(err.Error(), "")
			return
		}
		var relay *server.Relay
		if !copied.Status().Complete {
			relay = handOn(o.Sync)
		}
		copied.Start()
		stopListening := svc.SyncWith(list.Listen(log))
		closeCopy = func() { stopListening(); stop() }
		if relay != nil {
			if !whenComplete(ctx, copied) {
				return
			}
			// What was saved through the relay meanwhile must be in the copy
			// before anyone reads there.
			relay.Close()
			catchUp, cancel := context.WithTimeout(ctx, 10*time.Second)
			_, err := copied.CatchUp(catchUp)
			cancel()
			if err != nil {
				log.Warn("the copy may lack the last changes for a moment", "err", err)
			}
		}
		gate.Ready(h)
	}()
	return func() {
		<-done
		closeCopy()
	}
}

const lostHere = "The database on this computer doesn’t answer. Restart the server."

// openWebCopy opens the copy; close also stops the database it is in.
func openWebCopy(ctx context.Context, home string, cfg *config.Config, list *weblist.List, log *slog.Logger) (c *replica.Copy, close func(), err error) {
	pg, err := localpg.Start(ctx, home, localpg.Options{Logger: log})
	if err != nil {
		return nil, nil, err
	}
	stop := func() {
		if err := pg.Close(); err != nil {
			log.Error("stop the local database", "err", err)
		}
	}
	if c, err = replica.Open(ctx, pg.Address(), cfg.DatabaseURL, list, log); err != nil {
		stop()
		return nil, nil, store.Explain(err, "")
	}
	return c, func() { c.Stop(); stop() }, nil
}

// whenComplete waits for the first download. False: ctx ended before.
func whenComplete(ctx context.Context, c *replica.Copy) bool {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for !c.Status().Complete {
		select {
		case <-ctx.Done():
			return false
		case <-tick.C:
		}
	}
	return true
}
