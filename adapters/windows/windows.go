// Package windows is for Windows 11. The panel itself is in app/.
package windows

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/ayydany/shard/core"
)

// Adapter is the one for Windows.
type Adapter struct{}

// ObsidianConfig is the path of Obsidian's own list of vaults.
func (Adapter) ObsidianConfig() string {
	return filepath.Join(os.Getenv("APPDATA"), "obsidian", "obsidian.json")
}

// TerminalCommand opens Claude in Windows Terminal. PowerShell gets the command
// encoded, because the terminal would split it at every semicolon.
func (Adapter) TerminalCommand(folder string, claudeArgs []string) []string {
	script := "& claude"
	for _, arg := range claudeArgs {
		script += " " + quote(arg)
	}
	var encoded []byte
	for _, unit := range utf16.Encode([]rune(script)) {
		encoded = binary.LittleEndian.AppendUint16(encoded, unit)
	}
	return []string{"wt.exe", "-d", folder, "powershell.exe", "-NoExit", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded)}
}

// quote makes text one argument. Windows PowerShell passes double quotes on as
// they are, so they need a backslash to reach the program.
func quote(text string) string {
	return "'" + strings.NewReplacer("'", "''", `"`, `\"`).Replace(text) + "'"
}

// Ask is not needed here, because the panel has its own field.
func (Adapter) Ask(string) (string, error) {
	return "", core.Problem("The add dialog only exists on macOS.")
}

// Ring is not needed here, because the panel shows the alarms.
func (Adapter) Ring(string, string) (core.Answer, error) {
	return "", core.Problem("On Windows, the Shard panel shows the alarms.")
}

// SessionsChanged does nothing, because the panel looks for itself.
func (Adapter) SessionsChanged(string, string) error { return nil }

// Download is the name of this desktop's file in a release.
func (Adapter) Download() string { return "shard-windows-amd64.zip" }

// Install only starts the installer, which has to wait until this program ends
// before it can replace it. What it says is in install.log.
func (Adapter) Install(folder string) error {
	log, err := os.Create(filepath.Join(folder, "install.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	run := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(folder, "install.ps1"))
	run.Stdout, run.Stderr = log, log
	run.SysProcAttr = hidden()
	return run.Start()
}
