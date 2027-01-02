package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What Shard shows on this machine: its tabs, and its place in the panel.
//
// The profile is decided here and nowhere else. A tab is either the journal or a
// list of rows, and each row says what `type` it is: heading, task, reminder,
// session, link, note, clear (nothing left to do) or story. The views only draw
// them.

// view is JSON for the views. Which keys it has depends on its kind or type.
type view = map[string]any

const followLaunchpad = "launchpad"

var (
	// The same split as Launchpad's two profiles: which inboxes, and which other tabs.
	profiles = map[string]struct{ inboxes, pages []string }{
		"personal": {[]string{"personal"}, []string{"reminders", "journal"}},
		"work":     {[]string{"work"}, []string{"sessions"}},
		"both":     {[]string{"personal", "work"}, []string{"reminders", "journal"}},
	}
	profileChoices = []string{followLaunchpad, "personal", "work", "both"}
	// The parts of Launchpad's briefing that fill an empty day.
	stories = []struct{ key, icon string }{
		{"memory", "view-history"}, {"focus", "starred-symbolic"}, {"fact", "help-about-symbolic"}}
)

func settingsPath() string { return filepath.Join(fromEnv("XDG_CONFIG_HOME", ".config"), "shard.json") }

type settings struct {
	Profile string `json:"profile"`
}

func profileChoice() string {
	var saved settings
	if data, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(data, &saved)
	}
	if slices.Contains(profileChoices, saved.Profile) {
		return saved.Profile
	}
	return followLaunchpad
}

// ChooseProfile decides what this machine shows.
func ChooseProfile(choice string) error {
	if !slices.Contains(profileChoices, choice) {
		return Problemf("Choose one of: %s.", strings.Join(profileChoices, ", "))
	}
	data, err := Encode(settings{choice})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(settingsPath()), 0o755); err != nil {
		return err
	}
	return writeText(settingsPath(), string(data)+"\n")
}

// namedInbox is an inbox with the name that commands use and the one people see.
type namedInbox struct {
	name, label string
	Snapshot
}

type overview struct {
	today     time.Time
	facts     Facts
	inboxes   []namedInbox
	reminders []Reminder
	journal   []JournalDay  // nil when the profile has no journal
	sessions  []WorkSession // nil when the profile has no sessions
}

// Overview is everything the views show. now is the local time.
func Overview(vault string, now time.Time, facts Facts) (any, error) {
	choice := profileChoice()
	profile := profiles[choice]
	if choice == followLaunchpad {
		profile = profiles[facts.Profile]
	}
	o := overview{today: DateOf(now), facts: facts}
	for _, name := range profile.inboxes {
		snapshot, err := OpenInbox(vault, name).Snapshot(o.today)
		if err != nil {
			return nil, err
		}
		o.inboxes = append(o.inboxes, namedInbox{name, strings.ToUpper(name[:1]) + name[1:], snapshot})
	}
	if slices.Contains(profile.pages, "reminders") {
		o.reminders = facts.Reminders
	}
	if slices.Contains(profile.pages, "journal") {
		days, err := OpenJournal(vault).Snapshot(o.today)
		if err != nil {
			return nil, err
		}
		o.journal = days
	}
	if slices.Contains(profile.pages, "sessions") {
		o.sessions = WorkSessions(vault)
	}

	today := o.todayTab()
	today["title"] = greeting(now.Hour())
	tabs := []view{today}
	for _, inbox := range o.inboxes {
		tabs = append(tabs, o.inboxTab(inbox))
	}
	if slices.Contains(profile.pages, "reminders") {
		rows := []view{}
		if facts.Error != "" {
			rows = append(rows, view{"type": "note", "text": staleText(facts)})
		}
		tabs = append(tabs, view{"name": "reminders", "kind": "list", "label": "Reminders", "count": len(o.reminders),
			"rows": append(rows, o.reminderRows(o.reminders)...), "empty": "Nothing needs your attention",
			"title": "Reminders", "subtitle": "From your vault"})
	}
	if o.journal != nil {
		written := 0
		for _, day := range o.journal {
			if len(day.Paragraphs) > 0 {
				written++
			}
		}
		tabs = append(tabs, view{"name": "journal", "kind": "journal", "label": "Journal", "count": 0, "days": o.journal,
			"title": "What happened?", "subtitle": fmt.Sprintf("%d of the last %d days written", written, len(o.journal))})
	}
	if o.sessions != nil {
		rows := []view{}
		for _, session := range o.sessions {
			links := slices.Concat([]Link{{"Open note", session.URL}}, session.Pulls, session.Files)
			rows = append(rows, view{"type": "session", "title": session.Title, "next": session.Next, "links": links})
		}
		tabs = append(tabs, view{"name": "sessions", "kind": "list", "label": "Sessions", "count": len(rows),
			"rows": rows, "empty": "No active sessions",
			"title": "Sessions", "subtitle": amount(len(rows), "active session")})
	}
	return view{
		"update":  AvailableUpdate(),
		"profile": view{"choice": choice, "launchpad": facts.Profile},
		"tabs":    tabs,
		"bar":     o.bar(),
	}, nil
}

func greeting(hour int) string {
	switch {
	case hour < 5 || hour >= 22:
		return "Still up?"
	case hour < 12:
		return "Good morning"
	case hour < 19:
		return "Good afternoon"
	}
	return "Good evening"
}

func staleText(facts Facts) string {
	if facts.Checked == "" {
		return facts.Error + " Open it to load your reminders."
	}
	return facts.Error + " Last checked " + facts.Checked + "."
}

// --- Rows ---

// choices is where a new task can go, and what can be cleared there. The first is
// the default.
func choices(inboxes ...namedInbox) []view {
	found := []view{}
	for _, inbox := range inboxes {
		found = append(found, view{"name": inbox.name, "label": inbox.label, "completed": inbox.Completed, "doneTags": inbox.DoneTags})
	}
	return found
}

func titled(label string, rows []view) []view {
	if len(rows) == 0 {
		return nil
	}
	return append([]view{{"type": "heading", "text": label}}, rows...)
}

func taskRow(task TaskView, inbox namedInbox, tag string) view {
	return view{"type": "task", "inbox": inbox.name, "task": task, "tag": tag}
}

func (o overview) inboxTab(inbox namedInbox) view {
	rows, open := []view{}, 0
	for _, group := range inbox.Groups {
		var tasks []view
		for _, task := range group.Tasks {
			tasks = append(tasks, taskRow(task, inbox, ""))
			if !task.Done {
				open++
			}
		}
		rows = append(rows, titled(group.Label, tasks)...)
	}
	label := "Tasks"
	if len(o.inboxes) > 1 {
		label = inbox.label
	}
	// No count: the Today tab beside it already has one.
	return view{"name": inbox.name, "kind": "list", "label": label,
		"count": 0, "url": inbox.URL, "inboxes": choices(inbox),
		"rows": rows, "empty": "Nothing in this inbox",
		"title": inbox.label + " tasks", "subtitle": amount(open, "open task")}
}

func (o overview) reminderRows(items []Reminder) []view {
	rows := []view{}
	for _, item := range items {
		// Obsidian does the dismissing, so that only works while it answers.
		key := item.Key
		if o.facts.Error != "" {
			key = nil
		}
		rows = append(rows, view{"type": "reminder", "level": item.Level, "html": item.HTML, "key": key, "journal": aboutJournal(item)})
	}
	return rows
}

func aboutJournal(item Reminder) bool {
	key, _ := item.Key.(string)
	return strings.HasPrefix(key, "journal-")
}

// todayTab has everything that matters today, and nothing that can wait.
func (o overview) todayTab() view {
	iso := o.today.Format(isoDate)
	waiting := 0
	var overdue, now, undated []view
	var ahead *TaskView
	aheadInbox := ""
	for i, inbox := range o.inboxes {
		// Among mixed tasks, only those outside the main inbox say where they are from.
		tag := ""
		if i > 0 {
			tag = inbox.label
		}
		for _, group := range inbox.Groups {
			for _, task := range group.Tasks {
				row := taskRow(task, inbox, tag)
				switch {
				case task.Date == iso: // What you finished today stays in sight.
					now = append(now, row)
				case task.Done:
					continue
				case task.Date == "":
					undated = append(undated, row)
				case task.Date < iso:
					overdue = append(overdue, row)
				default:
					if ahead == nil || task.Date < ahead.Date {
						ahead, aheadInbox = &task, inbox.name
					}
					continue
				}
				if !task.Done {
					waiting++
				}
			}
		}
	}
	var pressing []Reminder
	journalNudge := ""
	for _, item := range o.reminders {
		if aboutJournal(item) {
			if journalNudge == "" {
				journalNudge = item.Plain
			}
		} else if item.Level != "info" {
			pressing = append(pressing, item)
		}
	}
	briefing := o.facts.Briefing
	if o.journal == nil {
		briefing = nil
	}

	idle := waiting == 0 && len(pressing) == 0
	rows := []view{}
	if idle {
		text := "All clear for today."
		if heading, ok := briefing["heading"]; ok {
			text = heading.Plain
		}
		rows = append(rows, view{"type": "clear", "text": text})
	}
	rows = append(rows, titled("Needs attention", o.reminderRows(pressing))...)
	rows = append(rows, titled("Earlier", overdue)...)
	rows = append(rows, titled("Today", now)...)
	rows = append(rows, titled("No date", undated)...)
	if waiting == 0 && ahead != nil {
		rows = append(rows, titled("Up next", []view{{
			"type": "link", "text": dayOf(*ahead, o.today) + ": " + ahead.Plain,
			"icon": "view-calendar-day", "action": "Show", "tab": aheadInbox}})...)
	}
	if o.journal != nil {
		link := view{"type": "link", "tab": "journal", "action": "Write", "icon": "document-edit", "text": "Nothing written today yet"}
		if journalNudge != "" {
			link["text"] = journalNudge
		}
		if len(o.journal[0].Paragraphs) > 0 {
			link["action"], link["icon"], link["text"] = "Add more", "checkmark", "You wrote today"
		}
		rows = append(rows, titled("Journal", []view{link})...)
	}
	var sessions, told []view
	for _, session := range o.sessions {
		sessions = append(sessions, view{"type": "link", "tab": "sessions", "action": "Show", "icon": "dialog-messages", "text": session.Title})
	}
	rows = append(rows, titled("Sessions", sessions)...)
	if idle {
		for _, story := range stories {
			if text, ok := briefing[story.key]; ok {
				told = append(told, view{"type": "story", "icon": story.icon, "html": text.HTML})
			}
		}
		rows = append(rows, titled("While you're here", told)...)
	}
	return view{"name": "today", "kind": "list", "label": "Today", "count": waiting + len(pressing),
		"inboxes": choices(o.inboxes...), "rows": rows, "empty": "",
		"subtitle": o.today.Format("Monday 2 January") + " · " + amount(waiting, "task") + " left"}
}

func dayOf(task TaskView, today time.Time) string {
	date, _ := time.Parse(isoDate, task.Date)
	return DayLabel(date, today)
}

// --- Panel ---

// bar takes turns between today's tasks and urgent reminders. When there are
// none, it gets the one task that comes next, marked as not `now`.
func (o overview) bar() view {
	iso := o.today.Format(isoDate)
	type entry struct{ date, text string }
	var due, later []entry
	for _, inbox := range o.inboxes {
		for _, group := range inbox.Groups {
			for _, task := range group.Tasks {
				if task.Done {
					continue
				}
				found := entry{task.Date, task.Plain}
				if task.Date != "" {
					found.text = group.Label + ": " + task.Plain
				}
				if task.Date > iso {
					later = append(later, found)
				} else {
					due = append(due, found)
				}
			}
		}
	}
	items, rest := []string{}, []string{}
	for _, task := range due {
		if task.date == iso {
			items = append(items, task.text)
		} else {
			rest = append(rest, task.text)
		}
	}
	summary := slices.Concat(items, rest)
	urgent, level := 0, "idle"
	if len(due) > 0 {
		level = "due"
	}
	for _, item := range o.reminders {
		summary = append(summary, item.Plain)
		switch item.Level {
		case "danger":
			items = append(items, item.Plain)
			urgent++
			level = "danger"
		case "warning":
			if level != "danger" {
				level = "warning"
			}
		}
	}
	now := len(items) > 0
	if next := due; !now {
		if len(next) == 0 {
			next = later
		}
		// The oldest overdue task, else the nearest one ahead. Undated ones last.
		if len(next) > 0 {
			items = append(items, slices.MinFunc(next, func(a, b entry) int {
				if (a.date == "") != (b.date == "") {
					return strings.Compare(b.date, a.date)
				}
				return strings.Compare(a.date, b.date)
			}).text)
		}
	}
	if summary == nil {
		summary = []string{}
	}
	return view{"items": items, "now": now, "count": len(due) + urgent, "level": level, "summary": summary}
}
