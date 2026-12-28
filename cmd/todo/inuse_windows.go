package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// agentsInUse names the agents whose bridge (`todo mcp`) runs from a folder
// that uninstalling deletes. Windows doesn't delete a running program, nor
// the log file it has open.
func agentsInUse() ([]string, error) {
	dirs := []string{windowsBinDir(), oldWindowsBinDir()}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe)) // the app's folder
	}
	return bridgesIn(dirs)
}

func bridgesIn(dirs []string) ([]string, error) {
	// Compared as files: a path can also be written with short (8.3) names.
	var ours []os.FileInfo
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if st, err := os.Stat(d); err == nil {
			ours = append(ours, st)
		}
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	defer windows.CloseHandle(snapshot)
	var names []string
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &e); err == nil; err = windows.Process32Next(snapshot, &e) {
		exe, args, err := programOf(e.ProcessID)
		if err != nil {
			continue // it ended, or belongs to someone else
		}
		name, ok := bridgeAgent(args)
		if !ok {
			continue
		}
		st, err := os.Stat(filepath.Dir(exe))
		if err != nil {
			continue
		}
		for _, d := range ours {
			if os.SameFile(st, d) {
				names = addName(names, name)
				break
			}
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	return names, nil
}

// programOf returns the file a process runs, and its arguments.
func programOf(pid uint32) (exe string, args []string, err error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", nil, err
	}
	defer windows.CloseHandle(h)
	path := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(path))
	if err := windows.QueryFullProcessImageName(h, 0, &path[0], &n); err != nil {
		return "", nil, err
	}
	// A command line has at most 32767 characters. The answer is an
	// NTUnicodeString that points at the text behind it; uint64s align it.
	buf := make([]uint64, (int(unsafe.Sizeof(windows.NTUnicodeString{}))+2*32768)/8+1)
	var size uint32
	if err := windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation,
		unsafe.Pointer(&buf[0]), uint32(len(buf)*8), &size); err != nil {
		return "", nil, err
	}
	line := (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String()
	if line == "" {
		return "", nil, errors.New("no command line")
	}
	args, err = windows.DecomposeCommandLine(line)
	return windows.UTF16ToString(path[:n]), args, err
}
