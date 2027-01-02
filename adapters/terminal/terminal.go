// Package terminal has what the adapters share about starting Claude.
package terminal

import (
	"os"
	"regexp"
	"strings"
)

var unsafe = regexp.MustCompile(`[^A-Za-z0-9_@%+=:,./-]`)

// Quote makes text one word for a shell.
func Quote(text string) string {
	if text != "" && !unsafe.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'"'"'`) + "'"
}

// Claude is the shell command that starts Claude.
func Claude(args []string) string {
	command := "claude"
	for _, arg := range args {
		command += " " + Quote(arg)
	}
	return command
}

// Kitty returns kitty's arguments. A login shell gives Claude the usual PATH, and
// the window stays open when Claude exits.
func Kitty(folder string, claudeArgs []string) []string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	script := Claude(claudeArgs) + "; exec " + Quote(shell) + " -l"
	return []string{"--single-instance", "--directory", folder, shell, "-lic", script}
}
