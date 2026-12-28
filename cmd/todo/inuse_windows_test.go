package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Not through uninstallCmd: a mistake there would uninstall the developer's
// own Fetchup.
func TestAgentsInUse(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// start runs a copy of the test binary, which sleeps, from dir.
	start := func(dir string, args ...string) (stop func()) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		exe, pidFile := filepath.Join(dir, "todo.exe"), filepath.Join(t.TempDir(), "pid")
		if err := copyFile(self, exe); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, args...)
		cmd.Env = append(os.Environ(), envSleeper+"="+pidFile)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		ended := false
		stop = func() {
			if !ended {
				ended = true
				cmd.Process.Kill()
				cmd.Wait()
			}
		}
		t.Cleanup(stop)
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if b, err := os.ReadFile(pidFile); err == nil && len(b) > 0 {
				return stop
			}
		}
		t.Fatal("the copy never started")
		return stop
	}
	expect := func(want ...string) {
		t.Helper()
		got, err := agentsInUse()
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("in use by %q, want %q", got, want)
		}
	}

	expect()
	start(filepath.Join(t.TempDir(), "elsewhere"), "mcp", "--agent", "antigravity")
	expect() // another copy of todo, which uninstalling leaves alone
	stopClaude := start(windowsBinDir(), "mcp", "--agent", "claude-code")
	start(oldWindowsBinDir(), "mcp", "--agent", "codex")
	expect("Claude Code", "Codex")
	if err := os.RemoveAll(windowsBinDir()); err == nil {
		t.Error("a running todo.exe could be deleted, so the check isn't needed")
	}
	stopClaude()
	expect("Codex")
}
