// Package kde is for Plasma on Linux. The widget itself is in plasmoid/.
package kde

import (
	"path/filepath"

	"github.com/ayydany/shard/adapters/terminal"
	"github.com/ayydany/shard/core"
)

// Adapter is the one for Plasma.
type Adapter struct{}

// ObsidianConfig is the path of Obsidian's own list of vaults.
func (Adapter) ObsidianConfig() string {
	return filepath.Join(core.Home(), ".config/obsidian/obsidian.json")
}

// TerminalCommand opens Claude in kitty.
func (Adapter) TerminalCommand(folder string, claudeArgs []string) []string {
	return append([]string{"kitty"}, terminal.Kitty(folder, claudeArgs)...)
}

// Ask is not needed here, because the widget has its own field.
func (Adapter) Ask(string) (string, error) {
	return "", core.Problem("The add dialog only exists on macOS.")
}

// SessionsChanged does nothing, because the widget looks for itself.
func (Adapter) SessionsChanged(string, string) error { return nil }
