package macos

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ayydany/shard/core"
)

// The menu in SwiftBar's text format, and the links that talk to SwiftBar.

const plugin = "shard"

var (
	order = []string{"waiting", "failed", "done", "running", "ready"}
	look  = map[string]struct{ label, icon, color string }{
		"waiting": {"Needs an answer", "exclamationmark.bubble.fill", "#df8e1d"},
		"failed":  {"Stopped with an error", "xmark.octagon.fill", "#d20f39"},
		"done":    {"Finished, your turn", "checkmark.circle.fill", "#40a02b"},
		"running": {"Running", "circle.dotted", "#1e66f5"},
		"ready":   {"Open, nothing asked yet", "circle", "#7c7f93"},
	}
)

// swiftbarURLs refresh the menu and, with a body, show a notification.
func swiftbarURLs(title, body string) []string {
	urls := []string{"swiftbar://refreshplugin?name=" + plugin}
	if body != "" {
		if title == "" {
			title = "Claude"
		}
		urls = append(urls, "swiftbar://notify?name="+plugin+"&title="+core.Quote(title)+"&body="+core.Quote(body))
	}
	return urls
}

// clean exists because titles end at '|', and a leading '-' would mean a submenu
// or separator.
func clean(text string) string {
	text = strings.Join(strings.Fields(strings.ReplaceAll(text, "|", "¦")), " ")
	if text = strings.TrimSpace(strings.TrimLeft(text, "-")); text == "" {
		return "Untitled"
	}
	return text
}

// item is one line of the menu. params are key=value.
func item(title string, depth int, params ...string) string {
	return strings.Repeat("--", depth) + clean(title) + " | " +
		strings.Join(append(slices.Clip(params), "emojize=false", "symbolize=false"), " ")
}

func rank(state string) int {
	if at := slices.Index(order, state); at >= 0 {
		return at
	}
	return len(order)
}

func ago(since float64, now time.Time) string {
	minutes := 0
	if since != 0 {
		minutes = int(float64(now.Unix())-since) / 60
	}
	switch {
	case minutes < 1:
		return "just now"
	case minutes < 60:
		return fmt.Sprintf("%d min", minutes)
	}
	return fmt.Sprintf("%d h", minutes/60)
}

// wrap breaks text between words, so that lines fit in the menu.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && utf8.RuneCountInString(line+" "+word) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	return append(lines, line)
}

// Menu is the whole menu. folders has the folder of each session that can be
// resumed, by key, and command is what the menu runs.
func Menu(sessions []core.WorkSession, live map[string]core.Live, folders map[string]string, inbox core.Snapshot, command string, now time.Time) string {
	run := func(args ...string) []string {
		params := []string{"bash=" + command}
		for i, arg := range args {
			params = append(params, "param"+strconv.Itoa(i+1)+"="+arg)
		}
		return append(params, "terminal=false", "refresh=true")
	}
	status := func(entry core.Live) string {
		look := look[entry.State.State]
		text := entry.Detail
		if text == "" {
			text = look.label
		}
		return item(text+" · "+ago(entry.Since, now), 0, "sfimage="+look.icon, "sfcolor="+look.color, "size=12", "length=70")
	}
	folderName := func(entry core.Live, fallback string) string {
		if entry.Cwd == "" {
			return fallback
		}
		return filepath.Base(entry.Cwd)
	}

	blocked, icon := 0, "bubble.left"
	for _, entry := range live {
		switch entry.State.State {
		case "waiting", "failed":
			blocked++
		case "running":
			icon = "ellipsis.bubble"
		}
	}
	out := []string{"| sfimage=" + icon}
	if blocked > 0 {
		out = []string{fmt.Sprintf("%d | sfimage=exclamationmark.bubble.fill", blocked)}
	}
	add := func(title string, depth int, params ...string) { out = append(out, item(title, depth, params...)) }

	out = append(out, "---")
	add("Work sessions", 0, "size=12")
	if len(sessions) == 0 {
		add("No active sessions in the vault", 0)
	}
	sessions = slices.Clone(sessions)
	slices.SortStableFunc(sessions, func(a, b core.WorkSession) int {
		return rank(live[a.Session].State.State) - rank(live[b.Session].State.State)
	})
	known := map[string]bool{}
	for _, session := range sessions {
		known[session.Session] = true
		entry, open := live[session.Session]
		add(session.Title, 0, "length=60")
		// A submenu belongs to the line just above it, so it comes before the status.
		if session.Next != "" {
			for _, line := range wrap("Next: "+clean(session.Next), 70) {
				add(line, 1, "size=12")
			}
			out = append(out, "-----")
		}
		if open {
			add("Open in a terminal: "+folderName(entry, "unknown folder"), 1)
		} else if folders[session.Key] != "" {
			add("Resume in Claude", 1, append([]string{"sfimage=play.fill"}, run("resume", session.Key)...)...)
		} else {
			add("Can't resume: the session isn't on this Mac", 1)
		}
		for _, pull := range session.Pulls {
			add("Open "+pull.Label, 1, "sfimage=arrow.triangle.pull", "href="+pull.URL)
		}
		add("Open session note", 1, "sfimage=doc.text", "href="+session.URL)
		for _, file := range session.Files {
			add(file.Label, 1, "sfimage=doc", "href="+file.URL)
		}
		if open {
			out = append(out, status(entry))
		} else if session.Next != "" {
			add(session.Next, 0, "size=12", "length=70")
		}
	}

	var others []string
	for id := range live {
		if !known[id] {
			others = append(others, id)
		}
	}
	slices.Sort(others)
	slices.SortStableFunc(others, func(a, b string) int { return rank(live[a].State.State) - rank(live[b].State.State) })
	if len(others) > 0 {
		out = append(out, "---")
		add("Other Claude sessions", 0, "size=12")
	}
	for _, id := range others {
		title := folderName(live[id], "Unknown folder")
		if live[id].Title != "" {
			title += ": " + live[id].Title
		}
		add(title, 0, "length=60")
		out = append(out, status(live[id]))
	}

	out = append(out, "---")
	add("Work inbox", 0, "size=12")
	add("Add a task…", 0, append([]string{"sfimage=plus"}, run("ask", "--profile", "work")...)...)
	for _, group := range inbox.Groups {
		for _, task := range group.Tasks {
			if task.Done {
				continue
			}
			add(fmt.Sprintf("%s (%s)", task.Plain, strings.ToLower(group.Label)), 0, "sfimage=square", "length=70")
			if slices.Contains(task.Tags, "claude") {
				add("Start with Claude", 1, append([]string{"sfimage=play.fill"}, run("start", task.ID, "--profile", "work")...)...)
			}
			add("Mark as done", 1, append([]string{"sfimage=checkmark"}, run("done", task.ID, "--profile", "work")...)...)
			for _, link := range task.Links {
				add("Open "+link.Label, 1, "sfimage=link", "href="+link.URL)
			}
		}
	}
	add("Open Work Inbox", 0, "sfimage=tray", "href="+inbox.URL)
	return strings.Join(out, "\n")
}

// UpdateItem is the end of the menu when there is a new version. It runs in a
// terminal, because the download takes a moment and could fail.
func UpdateItem(version, command string) string {
	return "\n---\n" + item("Update to "+version, 0, "sfimage=arrow.down.circle", "bash="+command, "param1=update", "terminal=true", "refresh=true")
}
