package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setUp(t *testing.T) (note string) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "claude"))
	t.Setenv("SHARD_VAULT", filepath.Join(root, "Vault"))
	note = filepath.Join(root, "Vault/00 Inbox/Personal Inbox.md")
	if err := os.MkdirAll(filepath.Dir(note), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note, []byte("# Inbox\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return note
}

func try(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, err strings.Builder
	code = run(args, strings.NewReader(stdin), &out, &err)
	return code, out.String(), err.String()
}

func TestCommands(t *testing.T) {
	note := setUp(t)
	// Options work on either side, and text may start with a dash.
	for _, args := range [][]string{
		{"add", "--date", "2026-12-29", "Via CLI"}, {"add", "- dashed text", "--date=2026-12-29"}, {"add", "--date", "2026-12-29", "--", "--profile"}} {
		if code, out, err := try("", args...); code != 0 || !strings.HasPrefix(out, "Undo with: shard undo ") {
			t.Fatal(args, code, out, err)
		}
	}
	text, _ := os.ReadFile(note)
	if !strings.Contains(string(text), "## 2026-12-29 Tuesday\n\n- [ ] Via CLI\n- [ ] - dashed text\n- [ ] --profile\n") {
		t.Fatal(string(text))
	}
	if code, _, err := try("", "done", "nope"); code != 1 || !strings.Contains(err, "no longer in the inbox") {
		t.Fatal(code, err)
	}
	if code, _, _ := try("", "journal", "--date", "2999-01-01", "x"); code != 1 {
		t.Fatal("the future was accepted")
	}
}

func TestUsage(t *testing.T) {
	setUp(t)
	for _, args := range [][]string{{}, {"nope"}, {"add"}, {"add", "a", "b"}, {"add", "--nope", "a"}, {"add", "a", "--date"},
		{"add", "--profile", "home", "a"}, {"hooks", "nope"}, {"list", "--max-age", "x"}} {
		if code, out, err := try("", args...); code != 2 || out != "" || err == "" {
			t.Error(args, code, out, err)
		}
	}
	for _, args := range [][]string{{"--help"}, {"add", "-h"}} {
		if code, out, err := try("", args...); code != 0 || out == "" || err != "" {
			t.Error(args, code, out, err)
		}
	}
}

func TestHookIsSilentEvenOnBadInput(t *testing.T) {
	setUp(t)
	for _, text := range []string{"", "not json", "[]", "null", `{"session_id": 3}`, `{"hook_event_name": {}, "session_id": "11111111-2222"}`} {
		if code, out, err := try(text, "hook"); code != 0 || out+err != "" {
			t.Error(text, code, out, err)
		}
	}
}

func TestAlarmsAsJSON(t *testing.T) {
	setUp(t)
	// Nothing rings on the first look, and a view needs a list either way.
	if code, out, err := try("", "alarms", "--as", "json"); code != 0 || out != "[]\n" {
		t.Fatal(code, out, err)
	}
	if code, out, err := try("", "snooze", "--profile", "work", "gone"); code != 0 || out+err != "" {
		t.Fatal(code, out, err)
	}
}
