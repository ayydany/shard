package windows

import "syscall"

// hidden gives a program a console that nobody sees, and that is its own.
func hidden() *syscall.SysProcAttr {
	const createNoWindow = 0x08000000
	return &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | createNoWindow}
}
