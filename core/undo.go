package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"
)

// The vault has no version history to fall back on, so every change to an inbox
// keeps the note as it was. Only the latest one can be undone, and only while
// the tasks are still as that change left them.
type change struct {
	Token  string `json:"token"`
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// splitFrontmatter exists because the Linter updates date_modified after an
// edit, and that must not get in the way.
func splitFrontmatter(text string) (front, body string) {
	if strings.HasPrefix(text, "---") {
		if end := strings.Index(text[3:], "\n---"); end >= 0 {
			return text[:end+7], text[end+7:]
		}
	}
	return "", text
}

func sameTasks(a, b string) bool {
	lines := func(text string) (found []string) {
		_, body := splitFrontmatter(text)
		for _, line := range plainLines(body) {
			if !blank(line) {
				found = append(found, strings.TrimRightFunc(line, isSpace))
			}
		}
		return found
	}
	return slices.Equal(lines(a), lines(b))
}

// remember returns the token that undoes this change.
func remember(path, before, after string) (string, error) {
	random := make([]byte, 4)
	rand.Read(random)
	saved := change{hex.EncodeToString(random), path, before, after}
	data, err := Encode(saved)
	if err != nil {
		return "", err
	}
	file, err := statePath("undo.json")
	if err != nil {
		return "", err
	}
	return saved.Token, writeText(file, string(data))
}

// Undo takes back the change with this token.
func Undo(token string) error {
	file, err := statePath("undo.json")
	if err != nil {
		return err
	}
	var saved change
	if data, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(data, &saved)
	}
	if saved.Token == "" || saved.Token != token {
		return Problem("Something else has changed since, so that can't be undone any more.")
	}
	err = editNote(saved.Path, func(text string) (string, error) {
		if !sameTasks(text, saved.After) {
			return "", Problem("The inbox has changed since, so that can't be undone any more.")
		}
		front, _ := splitFrontmatter(text)
		_, body := splitFrontmatter(saved.Before)
		return front + body, nil
	})
	if err != nil {
		return err
	}
	return os.Remove(file)
}
