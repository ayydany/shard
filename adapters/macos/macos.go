// Package macos is for macOS with a SwiftBar menu.
package macos

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ayydany/shard/adapters/terminal"
	"github.com/ayydany/shard/core"
)

// Adapter is the one for macOS.
type Adapter struct{}

var kittyApps = []string{"/Applications/kitty.app", filepath.Join(core.Home(), "Applications/kitty.app")}

// ObsidianConfig is the path of Obsidian's own list of vaults.
func (Adapter) ObsidianConfig() string {
	return filepath.Join(core.Home(), "Library/Application Support/obsidian/obsidian.json")
}

// TerminalCommand opens Claude in kitty when it is installed, else in Terminal.
func (Adapter) TerminalCommand(folder string, claudeArgs []string) []string {
	for _, app := range kittyApps {
		if _, err := os.Stat(app); err == nil {
			return append([]string{"open", "-na", "kitty", "--args"}, terminal.Kitty(folder, claudeArgs)...)
		}
	}
	line := "cd " + terminal.Quote(folder) + " && " + terminal.Claude(claudeArgs)
	return []string{"osascript", "-e", "on run argv", "-e", `tell application "Terminal"`, "-e", "activate",
		"-e", "do script (item 1 of argv)", "-e", "end tell", "-e", "end run", line}
}

// Ask shows a dialog. The answer is empty when cancelled.
func (Adapter) Ask(prompt string) (string, error) {
	out, err := exec.Command("osascript", "-e", "on run argv", "-e", "activate",
		"-e", `text returned of (display dialog (item 1 of argv) default answer "" with title "Shard" `+
			`buttons {"Cancel", "Add"} default button "Add")`, "-e", "end run", prompt).Output()
	if _, cancelled := err.(*exec.ExitError); cancelled {
		return "", nil
	}
	return strings.TrimSpace(string(out)), err
}

// Ring does not exist yet, and nothing on macOS looks for alarms.
func (Adapter) Ring(string, string) (core.Answer, error) {
	return "", core.Problem("Alarms only exist on Linux.")
}

// SessionsChanged refreshes the menu, and shows a notification for a notice.
func (Adapter) SessionsChanged(title, notice string) error {
	var problems []error
	for _, url := range swiftbarURLs(title, notice) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		problems = append(problems, exec.CommandContext(ctx, "open", "-g", url).Run())
		cancel()
	}
	return errors.Join(problems...)
}

// Download is the name of this desktop's file in a release.
func (Adapter) Download() string { return "shard-macos-" + runtime.GOARCH + ".tar.gz" }

// Install also refreshes the menu.
func (Adapter) Install(folder string) error { return terminal.Install(folder) }
