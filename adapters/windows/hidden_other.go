//go:build !windows

package windows

import "syscall"

func hidden() *syscall.SysProcAttr { return nil }
