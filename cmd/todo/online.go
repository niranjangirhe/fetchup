package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/niranjangirhe/fetchup/internal/api"
	"github.com/niranjangirhe/fetchup/internal/config"
	"github.com/niranjangirhe/fetchup/internal/server"
	"github.com/niranjangirhe/fetchup/internal/store"
)

// serveOnline is `todo online`: the server on a host such as Render, for a
// list in an online database. Everything it needs comes from environment
// variables, and it keeps nothing on the disk, which such hosts empty.
func serveOnline(ctx context.Context, getenv func(string) string) error {
	cfg, base, err := onlineConfig(getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(cfg.Port))
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	// No Shutdown: the host starts and stops it.
	opt := server.Options{
		Token: cfg.Token, Version: version, UserName: cfg.UserName, BaseURL: base, Logger: log, Online: true,
	}
	gate := server.NewGate(opt)
	closeDatabase := serveDatabase(ctx, cfg, gate, opt, log, func(ctx context.Context) (*store.DB, api.Sync, func(), error) {
		db, err := store.OpenAsIs(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, api.Sync{}, nil, store.Explain(err, cfg.DatabaseURL)
		}
		return db, api.Sync{}, func() { db.Close() }, nil
	})
	err = server.Serve(ctx, ln, gate, log)
	stop()
	closeDatabase()
	return err
}

// onlineConfig reads the settings. Errors name them, but never their values.
func onlineConfig(getenv func(string) string) (cfg *config.Config, base string, err error) {
	get := func(names ...string) string {
		for _, n := range names {
			if v := strings.TrimSpace(getenv(n)); v != "" {
				return v
			}
		}
		return ""
	}
	cfg = &config.Config{
		Port:        config.DefaultPort,
		Token:       get("FETCHUP_KEY"),
		DatabaseURL: get("FETCHUP_DATABASE_URL"),
		Sync:        "off", // there is no local copy
		UserName:    get("FETCHUP_USER_NAME"),
	}
	if cfg.UserName == "" {
		cfg.UserName = "me"
	}
	if len(cfg.Token) < server.MinOnlineKey {
		return nil, "", fmt.Errorf("FETCHUP_KEY must be set to a random text of at least %d characters: whoever has it can read and change the whole list", server.MinOnlineKey)
	}
	if cfg.DatabaseURL == "" {
		return nil, "", errors.New("FETCHUP_DATABASE_URL must be set to the address of the online database, postgres://user:password@host/name")
	}
	if _, err := store.ParseAddress(cfg.DatabaseURL); err != nil {
		return nil, "", fmt.Errorf("FETCHUP_DATABASE_URL: %w", err)
	}
	if p := get("PORT"); p != "" {
		if cfg.Port, err = strconv.Atoi(p); err != nil {
			return nil, "", errors.New("PORT must be a number")
		}
	}
	if err := cfg.Validate(); err != nil {
		return nil, "", err
	}
	// Render sets the second one.
	if base = get("FETCHUP_URL", "RENDER_EXTERNAL_URL"); base == "" {
		base = cfg.LocalURL()
	}
	return cfg, base, nil
}
