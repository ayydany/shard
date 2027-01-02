// Package kde is for Plasma on Linux. The widget itself is in plasmoid/.
package kde

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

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

// Ring shows a notification that stays, also during Do Not Disturb.
func (Adapter) Ring(title, text string) (core.Answer, error) {
	// Plasma reads the text as markup, but not the title.
	text = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
	out, err := exec.Command("notify-send", "--app-name=Shard", "--app-icon=view-task", "--urgency=critical", "--expire-time=0",
		"--hint=string:sound-name:alarm-clock-elapsed", "--action="+string(core.AnswerDone)+"=Done",
		fmt.Sprintf("--action=%s=Snooze %.0f min", core.AnswerSnooze, core.SnoozeTime.Minutes()), "--", title, text).Output()
	return core.Answer(strings.TrimSpace(string(out))), err
}

// SessionsChanged does nothing, because the widget looks for itself.
func (Adapter) SessionsChanged(string, string) error { return nil }

// Download is the name of this desktop's file in a release.
func (Adapter) Download() string { return "shard-linux-" + runtime.GOARCH + ".tar.gz" }

// Install also restarts Plasma, which keeps the old widget in memory.
func (Adapter) Install(folder string) error {
	if err := terminal.Install(folder); err != nil {
		return err
	}
	const service = "plasma-plasmashell.service"
	if exec.Command("systemctl", "--user", "--quiet", "is-active", service).Run() != nil {
		return nil
	}
	// The widget may have started this, so it can't wait for its own end.
	return exec.Command("systemctl", "--user", "--no-block", "restart", service).Run()
}
