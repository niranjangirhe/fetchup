package localpg

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// isPostgres reports whether pid is a Postgres. Windows doesn't show other
// programs' arguments, so the data folder isn't checked.
func isPostgres(pid int, _ string) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil || code != 259 { // STILL_ACTIVE
		return false
	}
	return runsPostgres(h)
}

func runsPostgres(h windows.Handle) bool {
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return false
	}
	return strings.EqualFold(filepath.Base(windows.UTF16ToString(buf[:n])), "postgres.exe")
}

// isAlive is a cheap check for a pid already known to be ours.
func isAlive(pid int) bool { return isPostgres(pid, "") }

// stopOrphans ends what is left of the Postgres that had this pid and is gone.
//
// Its other processes normally notice and end by themselves, but one can stay
// for good: shared memory disappears with the main process on Windows, and an
// autovacuum launcher that was about to open some retries every second and
// never looks whether the main process still lives. It keeps postgres.log and
// the port open, so no new Postgres can start. Ending it is safe: the next
// start replays the write-ahead log anyway.
func stopOrphans(pid int) error {
	// The pid may belong to another program by now, even another Postgres.
	// What that one started is younger than itself, and is left alone.
	before := int64(1<<63 - 1)
	if h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)); err == nil {
		var code uint32
		err = windows.GetExitCodeProcess(h, &code)
		if err == nil && code == 259 { // STILL_ACTIVE
			before, err = startTime(h)
		}
		windows.CloseHandle(h)
		if err != nil {
			return fmt.Errorf("look at process %d: %w", pid, err)
		}
	} else if !errors.Is(err, windows.ERROR_INVALID_PARAMETER) { // that one means: no such process
		return nil // someone else's, as ours can always be opened
	}

	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return fmt.Errorf("list processes: %w", err)
	}
	defer windows.CloseHandle(snapshot)
	children := map[uint32][]uint32{} // the Postgres processes each one started
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &e); err == nil; err = windows.Process32Next(snapshot, &e) {
		if strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), "postgres.exe") {
			children[e.ParentProcessID] = append(children[e.ParentProcessID], e.ProcessID)
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return fmt.Errorf("list processes: %w", err)
	}
	var errs []error
	for _, orphan := range children[uint32(pid)] {
		// One with children is the main process of another Postgres, whose
		// pg_ctl got the pid of ours and has ended.
		if len(children[orphan]) > 0 {
			continue
		}
		if err := stopOrphan(orphan, before); err != nil {
			errs = append(errs, fmt.Errorf("stop process %d, left by a Postgres that is gone: %w", orphan, err))
		}
	}
	return errors.Join(errs...)
}

// stopOrphan ends a Postgres process that started before the given time, and
// waits until it is gone, and with it the files it had open.
func stopOrphan(pid uint32, before int64) error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil // it ended by itself
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	started, err := startTime(h)
	if err != nil {
		return err
	}
	if started >= before || !runsPostgres(h) {
		return nil
	}
	// This fails if it is ending already; then waiting is enough.
	stopErr := windows.TerminateProcess(h, 1)
	if ev, err := windows.WaitForSingleObject(h, 5000); err != nil {
		return err
	} else if ev != windows.WAIT_OBJECT_0 {
		return errors.Join(errors.New("it is still there"), stopErr)
	}
	return nil
}

func startTime(h windows.Handle) (int64, error) {
	var created, exited, kernel, user windows.Filetime
	err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user)
	return created.Nanoseconds(), err
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
