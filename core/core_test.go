package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

const (
	sampleNote = `---
title: Inbox
---

# Inbox

## 2026-12-20 Sunday

- [ ] Old task

## 2026-12-26 Saturday

- [x] Finished [[Some/Note|Note]] #claude
	- [ ] Loose end
- [ ] Same
- [ ] Same

## 2026-12-28 Monday

- [ ] Parent
	- [ ] Child
		A detail line
`
	claudeID = "11111111-2222-3333-4444-555555555555"
)

// fixture is a small made-up vault, with all of Shard's own files beside it.
type fixture struct {
	*testing.T
	root, vault, note string
	inbox             Inbox
}

func setUp(t *testing.T) fixture {
	root := t.TempDir()
	f := fixture{T: t, root: root, vault: filepath.Join(root, "My Vault")}
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "claude"))
	t.Setenv("SHARD_VAULT", f.vault)
	f.inbox = OpenInbox(f.vault, "personal")
	f.note = f.inbox.Path
	f.write(f.note, sampleNote)
	f.write(OpenInbox(f.vault, "work").Path, "# Inbox\n")
	return f
}

func (f fixture) write(path, text string) {
	f.Helper()
	f.ok(os.MkdirAll(filepath.Dir(path), 0o755))
	f.ok(os.WriteFile(path, []byte(text), 0o644))
}

func (f fixture) read(path string) string {
	f.Helper()
	data, err := os.ReadFile(path)
	f.ok(err)
	return string(data)
}

func (f fixture) ok(err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}

// done is for the changes that also return a token.
func (f fixture) done(token string, err error) string {
	f.Helper()
	f.ok(err)
	return token
}

// refused checks for a Problem, which is an error that people can read.
func (f fixture) refused(err error) {
	f.Helper()
	var problem Problem
	if !errors.As(err, &problem) {
		f.Fatalf("expected a Problem, got %v", err)
	}
}

func (f fixture) has(text string, parts ...string) {
	f.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			f.Fatalf("expected %q in:\n%s", part, text)
		}
	}
}

func equal(t testing.TB, got, want any) {
	t.Helper()
	a, err := Encode(got)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("\n got %s\nwant %s", a, b)
	}
}

func (f fixture) tasks() []TaskView {
	f.Helper()
	snapshot, err := f.inbox.Snapshot(today)
	f.ok(err)
	var found []TaskView
	for _, group := range snapshot.Groups {
		found = append(found, group.Tasks...)
	}
	return found
}

func (f fixture) id(plain string, nth int) string {
	f.Helper()
	for _, task := range f.tasks() {
		if task.Plain == plain {
			if nth == 0 {
				return task.ID
			}
			nth--
		}
	}
	f.Fatalf("no task %q", plain)
	return ""
}

func (f fixture) childOfLast() TaskView {
	tasks := f.tasks()
	return tasks[len(tasks)-1].Children[0]
}

func TestFindVault(t *testing.T) {
	f := setUp(t)
	t.Setenv("SHARD_VAULT", "")
	config := filepath.Join(f.root, "obsidian.json")
	_, err := FindVault(config)
	f.refused(err)
	// The first one in the file wins, so the order has to hold.
	second := filepath.Join(f.root, "Second")
	f.ok(os.MkdirAll(filepath.Join(second, inboxDir), 0o755))
	f.write(config, `{"vaults": {"z": {"path": "/nowhere"}, "y": {"path": "`+filepath.ToSlash(f.vault)+`"}, "a": {"path": "`+filepath.ToSlash(second)+`"}}}`)
	found, err := FindVault(config)
	f.ok(err)
	equal(t, found, f.vault)
}

func TestDays(t *testing.T) {
	for typed, want := range map[string]string{
		"tomorrow": "2026-12-27", "Monday": "2026-12-28", "saturday": "2027-01-02", " Yesterday ": "2026-12-25", "2027-02-03": "2027-02-03"} {
		date, err := ParseDay(typed, today)
		if err != nil {
			t.Fatal(err)
		}
		equal(t, date.Format(isoDate), want)
	}
	for _, typed := range []string{"someday", "2026-02-30", ""} {
		if _, err := ParseDay(typed, today); err == nil {
			t.Fatalf("%q was accepted", typed)
		}
	}
}

func TestMarkup(t *testing.T) {
	out := render("Run `a <b>` in [[X/Y|Z & co]], see [t](file:///etc) https://e.com/p#frag **now** #claude", "/x/My Vault")
	equal(t, out.Tags, []string{"claude"})
	equal(t, out.Links, []Link{{"Z & co", "obsidian://open?vault=My%20Vault&file=X%2FY"}, {"https://e.com/p#frag", "https://e.com/p#frag"}})
	if !strings.Contains(out.HTML, "<code>a &lt;b&gt;</code>") || strings.Contains(out.HTML, "file:") {
		t.Fatal(out.HTML)
	}
	equal(t, render("a#no é#no #sí/x-1 #yes/é-1 \u00a0#nbsp", "/v").Tags, []string{"sí/x-1", "yes/é-1", "nbsp"})
}

func TestEmptyListsAreNotNull(t *testing.T) {
	// The widget loops over these without checking.
	data, err := json.Marshal(render("plain", "/v"))
	if err != nil {
		t.Fatal(err)
	}
	equal(t, json.RawMessage(data), json.RawMessage(`{"plain":"plain","html":"plain","links":[],"tags":[]}`))
}
