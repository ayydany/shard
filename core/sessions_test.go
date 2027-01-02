package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const handoff = `---
title: "Fix: the thing"
status: active
summary: "Draft in https://github.com/acme/app/pull/7"
next: "Review | merge"
session: ` + claudeID + `
tags:
  - work
---
`

func setUpSessions(t *testing.T) fixture {
	f := setUp(t)
	folder := filepath.Join(f.vault, "20 Active Efforts/Work/Sessions/Thing")
	f.write(filepath.Join(folder, "LOG.md"), handoff)
	f.write(filepath.Join(folder, "Messages.md"), "hi")
	real := claudePID
	t.Cleanup(func() { claudePID = real })
	claudePID = os.Getpid
	return f
}

// fire sends a hook event, with fields as JSON, and returns the notice.
func (f fixture) fire(name, fields string) string {
	f.Helper()
	event := HookEvent{"hook_event_name": name, "session_id": claudeID, "cwd": "/w/app"}
	f.ok(json.Unmarshal([]byte("{"+fields+"}"), &event))
	_, _, notice, err := Record(event, time.Now())
	f.ok(err)
	return notice
}

func (f fixture) live() map[string]Live {
	f.Helper()
	live, err := LiveSessions()
	f.ok(err)
	return live
}

func (f fixture) state(want string) {
	f.Helper()
	equal(f, f.live()[claudeID].State.State, want)
}

func TestReadsHandoffNotes(t *testing.T) {
	f := setUpSessions(t)
	f.write(filepath.Join(f.vault, "00 Inbox/Mine/LOG.md"), strings.Replace(handoff, "- work", "- personal", 1))
	sessions := WorkSessions(f.vault)
	equal(t, len(sessions), 1)
	found := sessions[0]
	equal(t, []string{found.Title, found.Next, found.Session, found.Pulls[0].Label, found.Files[0].Label},
		[]string{"Fix: the thing", "Review | merge", claudeID, "acme/app#7", "Messages"})
}

func TestPermissionWaitEndsWithItsOwnTool(t *testing.T) {
	f := setUpSessions(t)
	f.fire("UserPromptSubmit", "")
	f.fire("PermissionRequest", `"tool_name": "Bash", "tool_input": {"command": "b"}`)
	f.state("waiting")
	f.fire("PostToolUse", `"tool_name": "Bash", "tool_input": {"command": "a"}`)
	f.state("waiting")
	equal(t, f.fire("Notification", `"notification_type": "permission_prompt", "message": "m"`), "Wants to use Bash")
	f.fire("PostToolUse", `"tool_name": "Bash", "tool_input": {"command": "b"}`)
	f.state("running")
}

func TestAnsweredQuestion(t *testing.T) {
	f := setUpSessions(t)
	f.fire("PermissionRequest", `"tool_name": "AskUserQuestion", "tool_input": {"q": 1}`)
	f.fire("PostToolUse", `"tool_name": "AskUserQuestion", "tool_input": {"q": 1, "answers": {}}`)
	f.state("running")
}

func TestLateToolEventDoesNotReopenAFinishedTurn(t *testing.T) {
	f := setUpSessions(t)
	f.fire("UserPromptSubmit", "")
	f.fire("Stop", "")
	f.fire("PostToolUse", `"tool_name": "Bash", "tool_input": {}`)
	f.state("done")
}

func TestNotifiesOnlyWhenLeftAlone(t *testing.T) {
	f := setUpSessions(t)
	equal(t, f.fire("Stop", ""), "")
	equal(t, f.fire("Notification", `"notification_type": "idle_prompt"`), "Finished, your turn")
	equal(t, f.fire("Notification", `"notification_type": "auth_success"`), "")
	equal(t, f.fire("StopFailure", `"error": "rate_limit"`), "Stopped: rate limit")
}

func TestCompactionKeepsTheState(t *testing.T) {
	f := setUpSessions(t)
	f.fire("UserPromptSubmit", "")
	f.fire("SessionStart", `"source": "compact"`)
	f.state("running")
}

func TestEndedAndCrashedSessionsDisappear(t *testing.T) {
	f := setUpSessions(t)
	f.fire("SessionStart", `"source": "startup"`)
	f.fire("SessionEnd", `"reason": "other"`)
	equal(t, len(f.live()), 0)
	claudePID = func() int { return 1 << 30 } // more than any system gives out
	f.fire("SessionStart", `"source": "startup"`)
	equal(t, len(f.live()), 0)
}

func TestSessionIDCannotLeaveTheStateFolder(t *testing.T) {
	f := setUpSessions(t)
	_, _, _, err := Record(HookEvent{"hook_event_name": "Stop", "session_id": "../../../etc/passwd"}, time.Now())
	f.refused(err)
}

func TestSessionFolder(t *testing.T) {
	f := setUpSessions(t)
	work := filepath.ToSlash(filepath.Join(f.root, "app"))
	f.ok(os.Mkdir(work, 0o755))
	f.write(filepath.Join(f.root, "claude/projects/-app", claudeID+".jsonl"),
		`{"type":"mode","long":"`+strings.Repeat("x", 200_000)+`"}`+"\n"+`{"cwd":"`+work+`"}`+"\n")
	equal(t, SessionFolder(claudeID), work)
	f.ok(os.Remove(work))
	equal(t, SessionFolder(claudeID), "")
}

func TestHooksKeepOtherSettings(t *testing.T) {
	f := setUp(t)
	path := filepath.Join(f.root, "claude/settings.json")
	// Neither in alphabetical order nor free of characters that HTML escapes.
	other := `{
  "theme": "dark",
  "hooks": {
    "Stop": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "a && b > c"
          }
        ]
      }
    ]
  },
  "model": "x"
}
`
	f.write(path, other)
	f.done(UpdateHooks(true))
	first := f.read(path)
	var installed struct {
		Hooks map[string][]struct{ Hooks []struct{ Async bool } }
	}
	f.ok(json.Unmarshal([]byte(first), &installed))
	equal(t, len(installed.Hooks["Stop"]), 2)
	equal(t, installed.Hooks["PostToolUse"][0].Hooks[0].Async, true)
	f.done(UpdateHooks(true))
	equal(t, f.read(path), first)
	equal(t, f.read(path+".before-shard"), other)
	f.done(UpdateHooks(false))
	equal(t, f.read(path), other)
}

func TestBrokenSettingsAreLeftAlone(t *testing.T) {
	f := setUp(t)
	path := filepath.Join(f.root, "claude/settings.json")
	for _, broken := range []string{"{ nope", "[]", `{"hooks": 3}`, `{"hooks": {"Stop": 3}}`} {
		f.write(path, broken)
		_, err := UpdateHooks(true)
		f.refused(err)
		equal(t, f.read(path), broken)
	}
}
