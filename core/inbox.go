package core

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Tasks sit under `## YYYY-MM-DD Weekday` headings. Each task gets an ID made
// from its heading and text, not its line number, so an ID still points at the
// right task after someone else has edited the note.

var (
	inboxNotes  = map[string]string{"personal": inboxDir + "/Personal Inbox.md", "work": inboxDir + "/Work Inbox.md"}
	taskLine    = regexp.MustCompile(`^([ \t]*)[-*+] \[(.)\] ?(.*)\n?$`)
	taskStart   = regexp.MustCompile(`^[ \t]*[-*+] \[.\] ?`)
	checkbox    = regexp.MustCompile(`\[.\]`)
	heading     = regexp.MustCompile(`^#{1,2} `)
	dateHeading = regexp.MustCompile(`^## (\d{4}-\d{2}-\d{2})(?:[^` + word + `]|$)`)
)

// Task is a line with a checkbox.
type Task struct {
	ID, Text  string
	Done      bool
	line, end int // end is the first line after it and everything indented under it
	indent    int
	children  []*Task
}

type section struct {
	heading   string
	date      time.Time // zero without one
	line, end int       // line is -1 for text before the first heading
	tasks     []*Task
}

func (s section) dated() bool { return !s.date.IsZero() }

func headingDate(line string) time.Time {
	if found := dateHeading.FindStringSubmatch(line); found != nil {
		if date, err := time.Parse(isoDate, found[1]); err == nil {
			return date
		}
	}
	return time.Time{}
}

// indentOf counts a tab as up to four spaces.
func indentOf(line string) int {
	width := 0
	for _, r := range line {
		switch r {
		case '\t':
			width += 4 - width%4
		case ' ':
			width++
		default:
			return width
		}
	}
	return width
}

func parseInbox(lines []string) []section {
	sections := []section{{line: -1}}
	for i, line := range lines {
		if heading.MatchString(line) {
			sections[len(sections)-1].end = i
			sections = append(sections, section{heading: line, date: headingDate(line), line: i})
		}
	}
	sections[len(sections)-1].end = len(lines)

	type open struct {
		task *Task
		path string
	}
	seen := map[string]int{}
	for s := range sections {
		section := &sections[s]
		var parents []open
		for i := section.line + 1; i < section.end; i++ {
			found := taskLine.FindStringSubmatch(lines[i])
			if found == nil {
				continue
			}
			indent := indentOf(found[1])
			for len(parents) > 0 && parents[len(parents)-1].task.indent >= indent {
				parents = parents[:len(parents)-1]
			}
			text := trim(found[3])
			siblings, path := &section.tasks, section.heading
			if len(parents) > 0 {
				parent := parents[len(parents)-1]
				siblings, path = &parent.task.children, parent.path
			}
			path += "\x1f" + text
			seen[path]++
			digest := sha1.Sum(fmt.Appendf(nil, "%s\x1f%d", path, seen[path]))
			end := i + 1
			for end < section.end && !blank(lines[end]) && indentOf(lines[end]) > indent {
				end++
			}
			task := &Task{ID: hex.EncodeToString(digest[:])[:12], Text: text, Done: found[2] == "x" || found[2] == "X",
				line: i, end: end, indent: indent}
			*siblings = append(*siblings, task)
			parents = append(parents, open{task, path})
		}
	}
	return sections
}

func findTask(lines []string, id string) (section, *Task, error) {
	var search func(tasks []*Task) *Task
	search = func(tasks []*Task) *Task {
		for _, task := range tasks {
			if task.ID == id {
				return task
			}
			if found := search(task.children); found != nil {
				return found
			}
		}
		return nil
	}
	for _, section := range parseInbox(lines) {
		if task := search(section.tasks); task != nil {
			return section, task, nil
		}
	}
	return section{}, nil, Problem("That task has changed or is no longer in the inbox.")
}

// insertBlock puts a block at the end of a date's section, adding the section in
// date order when it is missing.
func insertBlock(lines []string, date time.Time, block []string) []string {
	sections := parseInbox(lines)
	for _, section := range sections {
		if section.dated() && section.date.Equal(date) {
			at := section.end
			for blank(lines[at-1]) {
				at--
			}
			var gap []string
			if at == section.line+1 {
				gap = []string{""}
			}
			return join(lines[:at], gap, block, lines[at:])
		}
	}
	added := join([]string{date.Format("## 2006-01-02 Monday"), ""}, block, []string{""})
	for _, section := range sections {
		if section.dated() && section.date.After(date) {
			return join(lines[:section.line], added, lines[section.line:])
		}
	}
	body := trimEnd(lines)
	if len(body) > 0 {
		body = join(body, []string{""})
	}
	return join(body, added)
}

func trimEnd(lines []string) []string {
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// dropEmptySections removes `## ` headings with nothing under them, or only the
// ones for a date.
func dropEmptySections(lines []string, only time.Time) []string {
	for _, section := range slices.Backward(parseInbox(lines)) {
		if !strings.HasPrefix(section.heading, "## ") || !only.IsZero() && !section.date.Equal(only) {
			continue
		}
		if len(trimEnd(lines[section.line+1:section.end])) == 0 {
			lines = join(lines[:section.line], lines[section.end:])
		}
	}
	return lines
}

// Inbox is one of the two inbox notes.
type Inbox struct {
	vault, note string
	Path        string
}

// OpenInbox takes personal or work.
func OpenInbox(vault, profile string) Inbox {
	return Inbox{vault, inboxNotes[profile], filepath.Join(vault, inboxNotes[profile])}
}

// Name is the note's own name.
func (b Inbox) Name() string { return strings.TrimSuffix(filepath.Base(b.Path), ".md") }

func (b Inbox) explain(err error) error {
	if missing(err) {
		return Problemf("%s was not found in the vault.", filepath.Base(b.Path))
	}
	return err
}

// change returns a token for undo, or none when nothing had to change.
func (b Inbox) change(edit func(lines []string) ([]string, error)) (string, error) {
	var before, after string
	err := editNote(b.Path, func(text string) (string, error) {
		lines, newline := splitNote(text)
		changed, err := edit(lines)
		if err != nil {
			return "", err
		}
		before, after = text, strings.Join(changed, newline)
		return after, nil
	})
	if err != nil {
		return "", b.explain(err)
	}
	if before == after {
		return "", nil
	}
	return remember(b.Path, before, after)
}

func taskText(text string) (string, error) {
	if text = oneLine(text); text == "" {
		return "", Problem("A task needs some text.")
	}
	return text, nil
}

// Add puts a new task at the end of a day.
func (b Inbox) Add(text string, date time.Time) (string, error) {
	text, err := taskText(text)
	if err != nil {
		return "", err
	}
	return b.change(func(lines []string) ([]string, error) {
		return insertBlock(lines, date, []string{"- [ ] " + text}), nil
	})
}

// SetDone ticks or unticks a task.
func (b Inbox) SetDone(id string, done bool) (string, error) {
	mark := "[ ]"
	if done {
		mark = "[x]"
	}
	return b.change(func(lines []string) ([]string, error) {
		_, task, err := findTask(lines, id)
		if err != nil || task.Done == done {
			return lines, err
		}
		line := lines[task.line]
		at := checkbox.FindStringIndex(line)
		lines[task.line] = line[:at[0]] + mark + line[at[1]:]
		return lines, nil
	})
}

// Edit changes only the text of a task.
func (b Inbox) Edit(id, text string) (string, error) {
	text, err := taskText(text)
	if err != nil {
		return "", err
	}
	return b.change(func(lines []string) ([]string, error) {
		_, task, err := findTask(lines, id)
		if err != nil {
			return nil, err
		}
		lines[task.line] = strings.TrimRight(taskStart.FindString(lines[task.line]), " ") + " " + text
		return lines, nil
	})
}

// take removes a task and everything under it, and its day when that is empty.
func take(lines []string, section section, task *Task) []string {
	rest := join(lines[:task.line], lines[task.end:])
	if section.dated() {
		rest = dropEmptySections(rest, section.date)
	}
	return rest
}

// Delete takes everything under the task with it.
func (b Inbox) Delete(id string) (string, error) {
	return b.change(func(lines []string) ([]string, error) {
		section, task, err := findTask(lines, id)
		if err != nil {
			return nil, err
		}
		return take(lines, section, task), nil
	})
}

// Move puts a task and everything under it on another day.
func (b Inbox) Move(id string, date time.Time) (string, error) {
	return b.change(func(lines []string) ([]string, error) {
		section, task, err := findTask(lines, id)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(section.tasks, task) {
			return nil, Problem("Only a whole task can move, not a subtask.")
		}
		if section.dated() && section.date.Equal(date) {
			return lines, nil
		}
		block := slices.Clone(lines[task.line:task.end])
		return insertBlock(take(lines, section, task), date, block), nil
	})
}

// clearable has the same rule as the vault's own clear_completed_tasks.js: a
// ticked task goes together with everything under it.
func (t *Task) clearable() bool { return t.Done && t.indent == 0 }

// allTags are the tags of a task and everything under it, in lower case, because
// Obsidian does not tell #Home from #home.
func (t *Task) allTags() []string {
	var tags []string
	for _, tag := range render(t.Text, "").Tags {
		tags = append(tags, strings.ToLower(tag))
	}
	for _, child := range t.children {
		tags = append(tags, child.allTags()...)
	}
	return tags
}

// Clear removes the ticked tasks, or with a tag only the ones that have it.
func (b Inbox) Clear(tag string) (string, error) {
	tag = strings.ToLower(strings.TrimPrefix(tag, "#"))
	return b.change(func(lines []string) ([]string, error) {
		var finished []*Task
		for _, section := range parseInbox(lines) {
			for _, task := range section.tasks {
				if task.clearable() && (tag == "" || slices.Contains(task.allTags(), tag)) {
					finished = append(finished, task)
				}
			}
		}
		if len(finished) == 0 {
			return lines, nil
		}
		for _, task := range slices.Backward(finished) {
			lines = join(lines[:task.line], lines[task.end:])
		}
		return dropEmptySections(lines, time.Time{}), nil
	})
}

func (b Inbox) lines() ([]string, error) {
	text, err := readText(b.Path)
	if err != nil {
		return nil, b.explain(err)
	}
	lines, _ := splitNote(text)
	return lines, nil
}

// Task finds a task by its ID.
func (b Inbox) Task(id string) (*Task, error) {
	lines, err := b.lines()
	if err != nil {
		return nil, err
	}
	_, task, err := findTask(lines, id)
	return task, err
}

// TaskView is a task as the views get it. Only whole tasks have a date.
type TaskView struct {
	ID   string `json:"id"`
	Done bool   `json:"done"`
	Text string `json:"text"`
	Rendered
	Children []TaskView `json:"children"`
	Date     string     `json:"date,omitempty"`
}

// Group is the tasks under one label.
type Group struct {
	Label string     `json:"label"`
	Tasks []TaskView `json:"tasks"`
}

// Snapshot is an inbox as it is now.
type Snapshot struct {
	URL       string
	Due       int
	Completed int      // how many tasks Clear would remove
	DoneTags  []string // the tags that Clear would find among them
	Groups    []Group
}

// Snapshot reads the inbox, with the days in order and undated tasks last.
func (b Inbox) Snapshot(today time.Time) (Snapshot, error) {
	out := Snapshot{URL: noteURL(b.vault, b.note), DoneTags: []string{}}
	lines, err := b.lines()
	if err != nil {
		return out, err
	}
	sections := parseInbox(lines)
	slices.SortStableFunc(sections, func(a, b section) int {
		if a.dated() != b.dated() {
			if a.dated() {
				return -1
			}
			return 1
		}
		return a.date.Compare(b.date)
	})
	var export func(tasks []*Task, date string) []TaskView
	export = func(tasks []*Task, date string) []TaskView {
		views := []TaskView{}
		for _, task := range tasks {
			views = append(views, TaskView{task.ID, task.Done, task.Text, render(task.Text, b.vault), export(task.children, ""), date})
		}
		return views
	}
	for _, section := range sections {
		if len(section.tasks) == 0 {
			continue
		}
		label, date := "No date", ""
		if section.dated() {
			label, date = DayLabel(section.date, today), section.date.Format(isoDate)
			if section.date.Before(today) {
				label = "Earlier"
			}
		}
		at := slices.IndexFunc(out.Groups, func(group Group) bool { return group.Label == label })
		if at < 0 {
			at = len(out.Groups)
			out.Groups = append(out.Groups, Group{Label: label})
		}
		out.Groups[at].Tasks = append(out.Groups[at].Tasks, export(section.tasks, date)...)
		for _, task := range section.tasks {
			if task.clearable() {
				out.Completed++
				out.DoneTags = append(out.DoneTags, task.allTags()...)
			}
			if !task.Done && !section.date.After(today) {
				out.Due++
			}
		}
	}
	slices.Sort(out.DoneTags)
	out.DoneTags = slices.Compact(out.DoneTags)
	return out, nil
}
