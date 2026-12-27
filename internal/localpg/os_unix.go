//go:build !windows

package localpg

import (
	"os"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// isPostgres reports whether pid is a Postgres running in dataDir.
func isPostgres(pid int, dataDir string) bool {
	cmd := exec.Command("ps", "-ww", "-o", "command=", "-p", strconv.Itoa(pid))
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	out, err := cmd.Output()
	return err == nil && strings.Contains(string(out), "postgres") && strings.Contains(string(out), dataDir)
}

// isAlive is a cheap check for a pid already known to be ours.
func isAlive(pid int) bool { return unix.Kill(pid, 0) == nil }

// stopOrphans has nothing to do here: the processes of a Postgres that was
// killed notice it and end. See os_windows.go for the one that doesn't.
func stopOrphans(int) error { return nil }

func hideWindow(*exec.Cmd) {}
