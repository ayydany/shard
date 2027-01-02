//go:build unix

package core

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// lockFile waits until nobody else has the lock. Closing the file releases it.
func lockFile(file *os.File) error {
	for {
		if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}

func replaceFile(from, to string) error { return os.Rename(from, to) }

func alive(pid int) bool {
	return pid <= 0 || !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

// processInfo returns the program that a process runs, and what started it.
func processInfo(pid int) (name string, parent int, found bool) {
	out, _ := exec.Command("ps", "-o", "ppid=,comm=", "-p", strconv.Itoa(pid)).Output()
	first, name, found := strings.Cut(strings.TrimSpace(string(out)), " ")
	parent, _ = strconv.Atoi(first)
	return strings.TrimSpace(name), parent, found
}
