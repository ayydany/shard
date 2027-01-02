package core

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Work sessions: the LOG.md handoff notes in the vault, joined with what Claude
// Code is doing on this machine right now.

var (
	sessionRoots = []string{"20 Active Efforts/Work/Sessions", inboxDir}
	pullRequest  = regexp.MustCompile(`https://github\.com/([` + word + `.-]+/[` + word + `.-]+)/pull/(\d+)`)
	sessionID    = regexp.MustCompile(`^[0-9A-Za-z-]{8,64}$`)
	yamlPair     = regexp.MustCompile(`^([` + word + `-]+):(?:[` + spaces + `]+(.*))?$`)
	yamlBlock    = regexp.MustCompile(`^[>|][+-]?$`)
	shells       = []string{"sh", "bash", "zsh", "dash", "fish"}
	// These get their answer added to their input, so only the name can be compared.
	askingTools    = []string{"AskUserQuestion", "ExitPlanMode"}
	waitingNotices = []string{"permission_prompt", "elicitation_dialog", "elicitation_url_dialog", "agent_needs_input"}
)

// --- Handoff notes ---

// property is a string or a flat list.
type property struct {
	text string
	list []string
}

func (p property) has(value string) bool {
	return slices.Contains(p.list, value) || strings.Contains(p.text, value)
}

// frontmatter reads the YAML that Obsidian writes for these notes: strings and
// flat lists.
func frontmatter(text string) map[string]property {
	data := map[string]property{}
	lines := plainLines(text)
	if trim(lines[0]) != "---" {
		return data
	}
	key := ""
	for _, line := range lines[1:] {
		plain := trim(line)
		if plain == "---" {
			break
		}
		current := data[key]
		if pair := yamlPair.FindStringSubmatch(line); pair != nil {
			key = pair[1]
			value := trim(pair[2])
			if yamlBlock.MatchString(value) {
				value = ""
			}
			data[key] = property{text: scalar(value)}
		} else if item, ok := strings.CutPrefix(strings.TrimLeftFunc(line, isSpace), "- "); ok && key != "" {
			data[key] = property{list: append(current.list, scalar(trim(item)))}
		} else if key != "" && plain != "" && current.list == nil {
			data[key] = property{text: trim(current.text + " " + plain)}
		}
	}
	return data
}

func scalar(value string) string {
	if len(value) < 2 || value[0] != value[len(value)-1] {
		return value
	}
	inside := value[1 : len(value)-1]
	switch value[0] {
	case '"':
		var text string
		if json.Unmarshal([]byte(value), &text) == nil {
			return text
		}
		return inside
	case '\'':
		return strings.ReplaceAll(inside, "''", "'")
	}
	return value
}

// WorkSession is an active handoff note. Session is empty without a usable ID.
type WorkSession struct {
	Key      string  `json:"key"`
	Title    string  `json:"title"`
	Next     string  `json:"next"`
	Session  string  `json:"session"`
	URL      string  `json:"url"`
	Files    []Link  `json:"files"`
	Pulls    []Link  `json:"pulls"`
	Modified float64 `json:"modified"`
}

// WorkSessions returns the active work handoffs, most recently edited first.
func WorkSessions(vault string) []WorkSession {
	found := []WorkSession{}
	for _, root := range sessionRoots {
		folders, _ := os.ReadDir(filepath.Join(vault, root))
		for _, folder := range folders {
			if session, ok := readSession(vault, root+"/"+folder.Name()); ok {
				found = append(found, session)
			}
		}
	}
	slices.SortStableFunc(found, func(a, b WorkSession) int {
		switch {
		case a.Modified > b.Modified:
			return -1
		case a.Modified < b.Modified:
			return 1
		}
		return 0
	})
	return found
}

func readSession(vault, folder string) (WorkSession, bool) {
	note := folder + "/LOG.md"
	info, err := os.Stat(filepath.Join(vault, note))
	if err != nil {
		return WorkSession{}, false
	}
	text, err := readText(filepath.Join(vault, note))
	if err != nil {
		return WorkSession{}, false
	}
	meta := frontmatter(text)
	if meta["status"].text != "active" || !meta["tags"].has("work") {
		return WorkSession{}, false
	}
	key := sha1.Sum([]byte(note))
	session := WorkSession{
		Key: hex.EncodeToString(key[:])[:12], Title: meta["title"].text, Next: meta["next"].text,
		URL: noteURL(vault, note), Files: []Link{}, Pulls: []Link{}, Modified: seconds(info.ModTime()),
	}
	if session.Title == "" {
		session.Title = filepath.Base(folder)
	}
	if id := meta["session"].text; sessionID.MatchString(id) {
		session.Session = id
	}
	files, _ := os.ReadDir(filepath.Join(vault, folder))
	for _, file := range files {
		if name, ok := strings.CutSuffix(file.Name(), ".md"); ok && name != "LOG" {
			session.Files = append(session.Files, Link{name, noteURL(vault, folder+"/"+file.Name())})
		}
	}
	for _, pull := range pullRequest.FindAllStringSubmatch(meta["summary"].text+" "+session.Next, -1) {
		link := Link{pull[1] + "#" + pull[2], "https://github.com/" + pull[1] + "/pull/" + pull[2]}
		if !slices.Contains(session.Pulls, link) {
			session.Pulls = append(session.Pulls, link)
		}
	}
	return session, true
}

// --- Claude's own session files ---

func claudeDir() string { return fromEnv("CLAUDE_CONFIG_DIR", ".claude") }

// SessionFolder is the folder a session was started in, which `claude --resume`
// needs. Empty when the session or its folder is not on this machine.
func SessionFolder(session string) string {
	projects, _ := os.ReadDir(filepath.Join(claudeDir(), "projects"))
	for _, project := range projects {
		file, err := os.Open(filepath.Join(claudeDir(), "projects", project.Name(), session+".jsonl"))
		if err != nil {
			continue
		}
		folder := firstFolder(file)
		file.Close()
		if folder == "" {
			continue
		}
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return folder
		}
		return ""
	}
	return ""
}

func firstFolder(transcript *os.File) string {
	// Not a Scanner, because these lines can be very long.
	reader := bufio.NewReader(transcript)
	for {
		line, err := reader.ReadBytes('\n')
		var entry struct {
			Cwd string `json:"cwd"`
		}
		if json.Unmarshal(line, &entry) == nil && entry.Cwd != "" {
			return entry.Cwd
		}
		if err != nil {
			return ""
		}
	}
}

// --- Live state, written by the Claude Code hooks ---

// State is ready, running, waiting (blocked on an answer), failed or done.
type State struct {
	State   string `json:"state"`
	Detail  string `json:"detail,omitempty"`
	Pending string `json:"pending,omitempty"`
}

// Live is a session that runs on this machine.
type Live struct {
	State
	PID   int     `json:"pid"`
	Cwd   string  `json:"cwd"`
	Title string  `json:"title"`
	Since float64 `json:"since"`
}

func liveDir() (string, error) {
	path, err := statePath("live")
	if err != nil {
		return "", err
	}
	return path, os.MkdirAll(path, 0o700)
}

// claudePID is the process that ran this hook, skipping the shell in between. It
// is a variable because a test has no Claude above it.
var claudePID = func() int {
	pid := os.Getppid()
	for range 4 {
		out, _ := exec.Command("ps", "-o", "ppid=,comm=", "-p", strconv.Itoa(pid)).Output()
		parent, name, found := strings.Cut(strings.TrimSpace(string(out)), " ")
		if !found {
			return 0
		}
		if !slices.Contains(shells, strings.TrimLeft(filepath.Base(strings.TrimSpace(name)), "-")) {
			return pid
		}
		pid, _ = strconv.Atoi(parent)
	}
	return 0
}

func alive(pid int) bool {
	return pid <= 0 || !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

// LiveSessions returns the sessions still running here, by ID. Files left by a
// closed terminal are removed.
func LiveSessions() (map[string]Live, error) {
	folder, err := liveDir()
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	found := map[string]Live{}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok {
			continue
		}
		path := filepath.Join(folder, file.Name())
		var entry Live
		if data, err := os.ReadFile(path); err != nil || json.Unmarshal(data, &entry) != nil {
			continue
		}
		if alive(entry.PID) {
			found[id] = entry
		} else {
			os.Remove(path)
		}
	}
	return found, nil
}

// HookEvent is what Claude Code sends to a hook. Its fields differ per event.
type HookEvent map[string]any

func (e HookEvent) text(key string) string {
	text, _ := e[key].(string)
	return text
}

// Session is the event's session ID.
func (e HookEvent) Session() string { return e.text("session_id") }

func (e HookEvent) pending() string {
	tool := e.text("tool_name")
	if slices.Contains(askingTools, tool) {
		return tool
	}
	// Keys come out sorted, so the same input always gives the same text.
	raw, _ := json.Marshal(e["tool_input"])
	sum := sha1.Sum(raw)
	return tool + ":" + hex.EncodeToString(sum[:])
}

// nextState returns the new state for a hook event, and what to notify about, if
// anything.
func nextState(entry State, event HookEvent) (State, string) {
	notice := event.text("notification_type")
	switch event.text("hook_event_name") {
	case "SessionStart":
		// Compaction happens in the middle of a turn, so it changes nothing.
		if event.text("source") == "compact" && entry.State != "" {
			return entry, ""
		}
		return State{State: "ready"}, ""
	case "UserPromptSubmit":
		return State{State: "running"}, ""
	case "PermissionRequest":
		detail := "Wants to use " + event.text("tool_name")
		if slices.Contains(askingTools, event.text("tool_name")) {
			detail = "Has a question for you"
		}
		return State{"waiting", detail, event.pending()}, ""
	case "PostToolUse":
		// This hook runs in the background and can arrive late, so it may only
		// end the wait that it belongs to.
		if entry.State == "waiting" && (entry.Pending == "" || entry.Pending == event.pending()) {
			return State{State: "running"}, ""
		}
	case "Notification":
		if slices.Contains(waitingNotices, notice) {
			entry.State = "waiting"
			if entry.Detail == "" {
				entry.Detail = event.text("message")
			}
			if entry.Detail == "" {
				entry.Detail = "Needs an answer"
			}
			return entry, entry.Detail
		}
		if notice == "idle_prompt" && entry.State != "waiting" {
			return State{State: "done"}, "Finished, your turn"
		}
	case "Stop", "Interrupt":
		return State{State: "done"}, ""
	case "StopFailure":
		reason := "unknown error"
		if given := event["error"]; given != nil && given != "" {
			reason = fmt.Sprint(given)
		}
		detail := "Stopped: " + strings.ReplaceAll(reason, "_", " ")
		return State{State: "failed", Detail: detail}, detail
	}
	return entry, ""
}

// Record stores one hook event. It returns whether the state changed, and what
// to notify about, if anything.
func Record(event HookEvent, now time.Time) (changed bool, entry Live, notice string, err error) {
	if !sessionID.MatchString(event.Session()) {
		return false, entry, "", Problem("The hook event has no usable session ID.")
	}
	folder, err := liveDir()
	if err != nil {
		return false, entry, "", err
	}
	path := filepath.Join(folder, event.Session()+".json")
	err = withLock("live", func() error {
		if data, err := os.ReadFile(path); err != nil || json.Unmarshal(data, &entry) != nil {
			entry = Live{}
		}
		if event.text("hook_event_name") == "SessionEnd" {
			changed = entry.State.State != ""
			if err := os.Remove(path); !missing(err) {
				return err
			}
			return nil
		}
		old := entry
		entry.State, notice = nextState(old.State, event)
		if entry.State.State == "" {
			return nil
		}
		if changed = entry.State != old.State; changed {
			entry.Since = seconds(now)
		}
		if entry.PID == 0 {
			entry.PID = claudePID()
		}
		if entry.Cwd == "" {
			entry.Cwd = event.text("cwd")
		}
		if title := event.text("session_title"); title != "" {
			entry.Title = title
		}
		if !changed && entry.Title == old.Title {
			return nil
		}
		data, err := Encode(entry)
		if err != nil {
			return err
		}
		return writeText(path, string(data))
	})
	return changed, entry, notice, err
}
