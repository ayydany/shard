package core

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type shownRow struct {
	Type, Text, HTML, Inbox, Tag string
	Key                          *string
	Task                         struct{ Plain string }
}

type shown struct {
	Tabs []struct {
		Name, Label, Title, Subtitle string
		Count                        int
		Inboxes                      []struct{ Name string }
		Rows                         []shownRow
	}
	Bar struct {
		Items, Summary []string
		Now            bool
		Count          int
		Level          string
	}
}

// show is what the views get, for reminders written as level: text.
func (f fixture) show(choice string, facts Facts, needs ...string) (out shown) {
	f.Helper()
	f.ok(ChooseProfile(choice))
	if facts.Profile == "" {
		facts.Profile = "personal"
	}
	for _, need := range needs {
		level, text, _ := strings.Cut(need, ": ")
		facts.Reminders = append(facts.Reminders, Reminder{text, level, render(text, f.vault)})
	}
	made, err := Overview(f.vault, today.Add(8*time.Hour), facts)
	f.ok(err)
	data, err := Encode(made)
	f.ok(err)
	f.ok(json.Unmarshal(data, &out))
	return out
}

// todayRows is the Today page, as `type: text`.
func (s shown) todayRows() []string {
	rows := []string{}
	for _, row := range s.Tabs[0].Rows {
		rows = append(rows, row.Type+": "+row.Text+row.Task.Plain+row.HTML)
	}
	return rows
}

func TestFollowsLaunchpadUntilToldOtherwise(t *testing.T) {
	f := setUp(t)
	equal(t, profileChoice(), "launchpad")
	tabs := func(choice, launchpad string) string {
		found := []string{}
		for _, tab := range f.show(choice, Facts{Profile: launchpad}).Tabs {
			found = append(found, tab.Name+"="+tab.Label)
		}
		return strings.Join(found, " ")
	}
	personal := "today=Today personal=Tasks reminders=Reminders journal=Journal"
	equal(t, tabs("launchpad", "personal"), personal)
	equal(t, tabs("launchpad", "work"), "today=Today work=Tasks sessions=Sessions")
	equal(t, tabs("personal", "work"), personal)
	equal(t, tabs("both", "work"), "today=Today personal=Personal work=Work reminders=Reminders journal=Journal")
	f.refused(ChooseProfile("home"))
}

func TestTodayPage(t *testing.T) {
	f := setUp(t)
	found := f.show("personal", Facts{}, "danger: IUC overdue", "info: A nice memory", "warning: journal-1")
	equal(t, found.todayRows(), []string{
		"heading: Needs attention", "reminder: IUC overdue", "heading: Earlier", "task: Old task",
		"heading: Today", "task: Finished Note", "task: Same", "task: Same", "heading: Journal", "link: journal-1"})
	equal(t, found.Tabs[0].Count, 4)
	equal(t, found.Tabs[0].Title, "Good morning")
}

func TestTodayPageWhenAllIsDone(t *testing.T) {
	f := setUp(t)
	f.write(f.note, "## 2026-12-26 Saturday\n\n- [x] Done\n\n## 2026-12-28 Monday\n\n- [ ] Later\n")
	day := filepath.Join(f.vault, "2026-12-26.md")
	f.write(day, "## What Happened Today\n\nThings\n")
	equal(t, f.show("personal", Facts{}).todayRows(), []string{"clear: All clear for today.", "heading: Today", "task: Done",
		"heading: Up next", "link: Mon 28 Dec: Later", "heading: Journal", "link: You wrote today"})
	f.write(f.note, "# Inbox\n")
	briefing := Facts{Briefing: map[string]Rendered{}}
	for _, key := range []string{"heading", "memory", "fact"} {
		briefing.Briefing[key] = render("A "+key, f.vault)
	}
	equal(t, f.show("work", briefing).todayRows(), []string{"clear: All clear for today."})
	rows := f.show("personal", briefing).todayRows()
	equal(t, rows[0], "clear: A heading")
	equal(t, rows[len(rows)-3:], []string{"heading: While you're here", "story: A memory", "story: A fact"})
	if rows := f.show("personal", briefing, "danger: IUC overdue").todayRows(); strings.Contains(strings.Join(rows, " "), "clear") {
		t.Fatal(rows)
	}
	equal(t, f.show("work", Facts{}).Tabs[0].Subtitle, "Saturday 26 December · No tasks left")
}

func TestGreeting(t *testing.T) {
	for hour, want := range map[int]string{3: "Still up?", 8: "Good morning", 12: "Good afternoon", 19: "Good evening", 23: "Still up?"} {
		equal(t, greeting(hour), want)
	}
}

func TestBothInboxesAreToldApart(t *testing.T) {
	f := setUp(t)
	f.done(OpenInbox(f.vault, "work").Add("Work thing", today))
	page := f.show("both", Facts{}).Tabs[0]
	equal(t, []string{page.Inboxes[0].Name, page.Inboxes[1].Name}, []string{"personal", "work"})
	found := []string{}
	for _, row := range page.Rows {
		if row.Inbox == "work" {
			found = append(found, row.Tag+": "+row.Task.Plain)
		}
	}
	equal(t, found, []string{"Work: Work thing"})
}

func TestRemindersFromAClosedObsidian(t *testing.T) {
	f := setUp(t)
	rows := f.show("personal", Facts{Error: "Obsidian is closed.", Checked: "Sat 21:40"}, "warning: x").Tabs[2].Rows
	equal(t, []string{rows[0].Type, rows[0].Text}, []string{"note", "Obsidian is closed. Last checked Sat 21:40."})
	if rows[1].Key != nil {
		t.Fatal("it can't be dismissed now")
	}
}

func TestTheBarOnlyCoversTheProfile(t *testing.T) {
	f := setUp(t)
	f.done(OpenInbox(f.vault, "work").Add("Work thing", today))
	bar := f.show("work", Facts{}, "danger: IUC overdue").Bar
	equal(t, []any{bar.Items, bar.Level}, []any{[]string{"Today: Work thing"}, "due"})
	equal(t, f.show("personal", Facts{}).Bar.Items, []string{"Today: Same", "Today: Same"})
}

func TestTheBarShowsTodayThenUrgent(t *testing.T) {
	f := setUp(t)
	f.done(OpenInbox(f.vault, "work").Add("Work thing", today))
	bar := f.show("both", Facts{}, "danger: IUC overdue", "warning: Backup soon").Bar
	equal(t, bar.Items, []string{"Today: Same", "Today: Same", "Today: Work thing", "IUC overdue"})
	equal(t, []any{bar.Now, bar.Count, bar.Level}, []any{true, 5, "danger"})
	equal(t, bar.Summary[3:], []string{"Earlier: Old task", "IUC overdue", "Backup soon"})
}

func TestTheBarFallsBackToTheNextTask(t *testing.T) {
	f := setUp(t)
	f.write(f.note, strings.ReplaceAll(sampleNote, "- [ ] Same\n", ""))
	bar := f.show("both", Facts{}, "warning: Backup soon").Bar
	equal(t, []any{bar.Items, bar.Now, bar.Level}, []any{[]string{"Earlier: Old task"}, false, "warning"})
	f.write(f.note, "## 2026-12-28 Monday\n\n- [ ] Later\n")
	bar = f.show("both", Facts{}).Bar
	equal(t, []any{bar.Items, bar.Now, bar.Count, bar.Level}, []any{[]string{"Mon 28 Dec: Later"}, false, 0, "idle"})
	f.write(f.note, "# Inbox\n")
	equal(t, f.show("both", Facts{}).Bar.Items, []string{})
}
