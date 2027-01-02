package core

import (
	"errors"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const (
	errorAccessDenied     = syscall.Errno(5)
	errorSharingViolation = syscall.Errno(32)
	errorInvalidParameter = syscall.Errno(87)

	lockExclusive = 2
	queryLimited  = 0x1000
	stillActive   = 259
)

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

// lockFile waits until nobody else has the lock. Closing the file releases it.
func lockFile(file *os.File) error {
	var at syscall.Overlapped
	ok, _, err := lockFileEx.Call(file.Fd(), lockExclusive, 0, 1, 0, uintptr(unsafe.Pointer(&at)))
	if ok == 0 {
		return err
	}
	return nil
}

// replaceFile tries for a moment, because Windows refuses while Obsidian, Sync or
// a virus scanner has the old file open.
func replaceFile(from, to string) error {
	for wait := 10 * time.Millisecond; ; wait *= 2 {
		err := os.Rename(from, to)
		busy := errors.Is(err, errorAccessDenied) || errors.Is(err, errorSharingViolation)
		if !busy || wait > time.Second {
			return err
		}
		time.Sleep(wait)
	}
}

func alive(pid int) bool {
	if pid <= 0 {
		return true
	}
	process, err := syscall.OpenProcess(queryLimited, false, uint32(pid))
	if err != nil {
		return !errors.Is(err, errorInvalidParameter)
	}
	defer syscall.CloseHandle(process)
	var code uint32
	return syscall.GetExitCodeProcess(process, &code) != nil || code == stillActive
}

// processInfo returns the program that a process runs, and what started it.
func processInfo(pid int) (name string, parent int, found bool) {
	all, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", 0, false
	}
	defer syscall.CloseHandle(all)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = syscall.Process32First(all, &entry); err == nil; err = syscall.Process32Next(all, &entry) {
		if int(entry.ProcessID) == pid {
			return syscall.UTF16ToString(entry.ExeFile[:]), int(entry.ParentProcessID), true
		}
	}
	return "", 0, false
}
