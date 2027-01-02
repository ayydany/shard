package core

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"time"
)

const hookCommand = "~/.local/bin/shard hook"

var (
	hookEvents = []string{"SessionStart", "UserPromptSubmit", "PermissionRequest", "PostToolUse",
		"Notification", "Stop", "StopFailure", "SessionEnd"}
	interruptSince = []int{2, 1, 335}
	versionNumber  = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)
)

// wantedEvents adds Interrupt, which only exists in newer versions. Without it, a
// turn stopped with Esc shows as running until Claude's idle notification.
func wantedEvents() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "claude", "--version").Output()
	found := versionNumber.FindSubmatch(out)
	if found == nil {
		return hookEvents
	}
	version := []int{}
	for _, part := range found[1:] {
		number, _ := strconv.Atoi(string(part))
		version = append(version, number)
	}
	if slices.Compare(version, interruptSince) < 0 {
		return hookEvents
	}
	return append(slices.Clone(hookEvents), "Interrupt")
}

// withoutOurs leaves every other hook as it is.
func withoutOurs(hooks object) (object, error) {
	var cleaned object
	for _, event := range hooks {
		var groups, kept []object
		if err := json.Unmarshal(event.value, &groups); err != nil {
			return nil, err
		}
		for _, group := range groups {
			var found, others []object
			if raw := group.get("hooks"); raw != nil {
				if err := json.Unmarshal(raw, &found); err != nil {
					return nil, err
				}
			}
			for _, hook := range found {
				var command string
				_ = json.Unmarshal(hook.get("command"), &command)
				if command != hookCommand {
					others = append(others, hook)
				}
			}
			if len(others) > 0 {
				raw, err := Encode(others)
				if err != nil {
					return nil, err
				}
				group.set("hooks", raw)
				kept = append(kept, group)
			}
		}
		if len(kept) > 0 {
			raw, err := Encode(kept)
			if err != nil {
				return nil, err
			}
			cleaned.set(event.key, raw)
		}
	}
	return cleaned, nil
}

func addOurs(hooks *object) error {
	type hook struct {
		Type    string `json:"type"`
		Command string `json:"command"`
		Timeout int    `json:"timeout"`
		Async   bool   `json:"async,omitempty"`
	}
	for _, event := range wantedEvents() {
		var groups []json.RawMessage
		if raw := hooks.get(event); raw != nil {
			if err := json.Unmarshal(raw, &groups); err != nil {
				return err
			}
		}
		group, err := Encode(map[string][]hook{"hooks": {{"command", hookCommand, 10, event == "PostToolUse"}}})
		if err != nil {
			return err
		}
		raw, err := Encode(append(groups, group))
		if err != nil {
			return err
		}
		hooks.set(event, raw)
	}
	return nil
}

func sameJSON(a, b []byte) bool {
	var left, right any
	return json.Unmarshal(a, &left) == nil && json.Unmarshal(b, &right) == nil && reflect.DeepEqual(left, right)
}

// UpdateHooks adds or removes the live-status hooks in Claude Code's
// settings.json, and says what it did.
func UpdateHooks(install bool) (string, error) {
	path := filepath.Join(claudeDir(), "settings.json")
	before, err := readText(path)
	if err != nil && !missing(err) {
		return "", err
	}
	unreadable := Problemf("%s is not valid JSON, so it was left alone.", path)
	var settings, old object
	if !blank(before) && json.Unmarshal([]byte(before), &settings) != nil {
		return "", unreadable
	}
	if raw := settings.get("hooks"); raw != nil && json.Unmarshal(raw, &old) != nil {
		return "", unreadable
	}
	hooks, err := withoutOurs(old)
	if err != nil {
		return "", unreadable
	}
	if install {
		if err := addOurs(&hooks); err != nil {
			return "", unreadable
		}
	}
	oldRaw, err := Encode(old)
	if err != nil {
		return "", err
	}
	raw, err := Encode(hooks)
	if err != nil {
		return "", err
	}
	if sameJSON(oldRaw, raw) {
		return "No hook changes needed in " + path + ".", nil
	}
	if len(hooks) > 0 {
		settings.set("hooks", raw)
	} else {
		settings.remove("hooks")
	}
	if before != "" {
		if err := backUp(path, before); err != nil {
			return "", err
		}
	}
	compact, err := Encode(settings)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := writeText(path, out.String()+"\n"); err != nil {
		return "", err
	}
	if install {
		return "Added the shard hooks in " + path + ".", nil
	}
	return "Removed the shard hooks in " + path + ".", nil
}

func backUp(path, text string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	backup := filepath.Join(filepath.Dir(path), "settings.json.before-shard")
	if err := writeText(backup, text); err != nil {
		return err
	}
	return os.Chmod(backup, info.Mode().Perm())
}
