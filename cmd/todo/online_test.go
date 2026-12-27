package main

import (
	"strings"
	"testing"
)

func TestOnlineConfig(t *testing.T) {
	const key, db = "0123456789abcdef0123456789abcdef", "postgres://sam:hunter2@db.example.com/list"
	with := func(env map[string]string) func(string) string {
		return func(name string) string { return env[name] }
	}
	cfg, base, err := onlineConfig(with(map[string]string{
		"FETCHUP_KEY": key + "\n", "FETCHUP_DATABASE_URL": db, "PORT": "10000", "RENDER_EXTERNAL_URL": "https://list.onrender.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != key || cfg.DatabaseURL != db || cfg.Port != 10000 || cfg.UsesCopy() || base != "https://list.onrender.com" {
		t.Errorf("config = %+v, %s", cfg, base)
	}

	for name, c := range map[string]struct {
		env  map[string]string
		want string
	}{
		"no key":         {map[string]string{"FETCHUP_DATABASE_URL": db}, "FETCHUP_KEY"},
		"short key":      {map[string]string{"FETCHUP_KEY": "hunter2", "FETCHUP_DATABASE_URL": db}, "FETCHUP_KEY"},
		"no database":    {map[string]string{"FETCHUP_KEY": key}, "FETCHUP_DATABASE_URL"},
		"not an address": {map[string]string{"FETCHUP_KEY": key, "FETCHUP_DATABASE_URL": "sam:hunter2@db"}, "FETCHUP_DATABASE_URL"},
		"bad port":       {map[string]string{"FETCHUP_KEY": key, "FETCHUP_DATABASE_URL": db, "PORT": "web"}, "PORT"},
	} {
		_, _, err := onlineConfig(with(c.env))
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
