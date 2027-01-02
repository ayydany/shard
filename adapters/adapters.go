// Package adapters fits Shard to the desktop it runs on.
package adapters

import (
	"errors"
	"io/fs"
	"os/exec"
	"syscall"

	"github.com/ayydany/shard/adapters/kde"
	"github.com/ayydany/shard/adapters/macos"
	"github.com/ayydany/shard/core"
)

// Adapter is what the command needs from a desktop.
type Adapter interface {
	// ObsidianConfig is the path of Obsidian's own list of vaults.
	ObsidianConfig() string
	// TerminalCommand opens Claude in a new terminal window.
	TerminalCommand(folder string, claudeArgs []string) []string
	// Ask shows a one-line dialog. The answer is empty when cancelled.
	Ask(prompt string) (string, error)
	// SessionsChanged hears that a Claude session has a new state, and maybe
	// something to notify about.
	SessionsChanged(title, notice string) error
}

// For returns the adapter for a system, by its GOOS name.
func For(system string) (Adapter, error) {
	switch system {
	case "darwin":
		return macos.Adapter{}, nil
	case "linux":
		return kde.Adapter{}, nil
	}
	return nil, core.Problemf("Shard has no adapter for %s yet.", system)
}

// OpenClaude starts Claude in its own terminal, which outlives this command.
func OpenClaude(adapter Adapter, folder string, claudeArgs ...string) error {
	command := adapter.TerminalCommand(folder, claudeArgs)
	run := exec.Command(command[0], command[1:]...)
	run.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err := run.Start()
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return core.Problem("No supported terminal was found.")
	}
	return err
}
