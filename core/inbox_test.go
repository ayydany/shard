package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	f := setUp(t)
	found, err := f.inbox.Snapshot(today)
	f.ok(err)
	labels := []string{}
	for _, group := range found.Groups {
		labels = append(labels, group.Label)
	}
	equal(t, labels, []string{"Earlier", "Today", "Mon 28 Dec"})
	equal(t, []int{found.Due, found.Completed}, []int{3, 1})
	equal(t, f.childOfLast().Plain, "Child")
}

func TestDoneChangesOnlyItsOwnLine(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.SetDone(f.id("Same", 1), true))
	equal(t, f.read(f.note), strings.Replace(sampleNote, "- [ ] Same\n- [ ] Same", "- [ ] Same\n- [x] Same", 1))
	f.done(f.inbox.SetDone(f.id("Same", 1), false))
	equal(t, f.read(f.note), sampleNote)
}

// IDs are in menus and open windows, so a new version must not change them.
func TestIDsStayTheSame(t *testing.T) {
	f := setUp(t)
	equal(t, []string{f.id("Old task", 0), f.id("Same", 1), f.childOfLast().ID}, []string{"ead3e165223b", "37beb89a1f09", "9e6cbfa3a441"})
}

func TestIDSurvivesEditsElsewhere(t *testing.T) {
	f := setUp(t)
	id := f.id("Old task", 0)
	f.write(f.note, strings.Replace(sampleNote, "# Inbox\n", "# Inbox\n\nNew text above\n", 1))
	f.done(f.inbox.SetDone(id, true))
	f.has(f.read(f.note), "- [x] Old task")
}

func TestChangedTaskIsRefused(t *testing.T) {
	f := setUp(t)
	id := f.id("Old task", 0)
	f.write(f.note, strings.Replace(sampleNote, "Old task", "Old task, reworded", 1))
	_, err := f.inbox.SetDone(id, true)
	f.refused(err)
}

func TestAdd(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.Add("  New\nthing ", today))
	equal(t, f.read(f.note), strings.Replace(sampleNote, "- [ ] Same\n\n", "- [ ] Same\n- [ ] New thing\n\n", 1))
	work := OpenInbox(f.vault, "work")
	f.done(work.Add("First", today))
	equal(t, f.read(work.Path), "# Inbox\n\n## 2026-12-26 Saturday\n\n- [ ] First\n")
}

func TestAddCreatesSectionsInDateOrder(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.Add("Middle", addDays(today, 1)))
	f.done(f.inbox.Add("Last", addDays(today, 6)))
	text := f.read(f.note)
	f.has(text, "- [ ] Same\n\n## 2026-12-27 Sunday\n\n- [ ] Middle\n\n## 2026-12-28 Monday\n")
	if !strings.HasSuffix(text, "A detail line\n\n## 2027-01-01 Friday\n\n- [ ] Last\n") {
		t.Fatal(text)
	}
}

func TestMoveTakesTheWholeTaskAndDropsTheEmptyDay(t *testing.T) {
	f := setUp(t)
	_, err := f.inbox.Move(f.childOfLast().ID, today)
	f.refused(err)
	f.done(f.inbox.Move(f.id("Parent", 0), today))
	text := f.read(f.note)
	if !strings.HasSuffix(strings.TrimSpace(text), "- [ ] Same\n- [ ] Parent\n\t- [ ] Child\n\t\tA detail line") || strings.Contains(text, "2026-12-28") {
		t.Fatal(text)
	}
}

func TestMoveThereAndBack(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.Move(f.id("Old task", 0), addDays(today, 1)))
	f.done(f.inbox.Move(f.id("Old task", 0), addDays(today, -6)))
	equal(t, f.read(f.note), sampleNote)
}

func TestEdit(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.Edit(f.id("Finished Note", 0), " Now  *different* "))
	equal(t, f.read(f.note), strings.Replace(sampleNote, "- [x] Finished [[Some/Note|Note]] #claude", "- [x] Now *different*", 1))
	f.done(f.inbox.Edit(f.childOfLast().ID, "Kid"))
	f.has(f.read(f.note), "\t- [ ] Kid\n\t\tA detail line")
	_, err := f.inbox.Edit(f.id("Old task", 0), "  ")
	f.refused(err)
}

func TestDeleteAndUndo(t *testing.T) {
	f := setUp(t)
	token := f.done(f.inbox.Delete(f.id("Parent", 0)))
	text := f.read(f.note)
	if strings.Contains(text, "Monday") || strings.Contains(text, "Child") {
		t.Fatal(text)
	}
	// The Linter touches the frontmatter and blank lines after an edit.
	touched := "title: Inbox\ndate_modified: now"
	f.write(f.note, strings.Replace(text, "title: Inbox", touched, 1)+"\n\n\n")
	f.ok(Undo(token))
	equal(t, f.read(f.note), strings.Replace(sampleNote, "title: Inbox", touched, 1))
	f.refused(Undo(token))
}

func TestDeleteASubtask(t *testing.T) {
	f := setUp(t)
	f.done(f.inbox.Delete(f.childOfLast().ID))
	if text := f.read(f.note); !strings.HasSuffix(text, "- [ ] Parent\n") {
		t.Fatal(text)
	}
}

func TestUndoNeverOverwritesNewerChanges(t *testing.T) {
	f := setUp(t)
	token := f.done(f.inbox.Delete(f.id("Old task", 0)))
	changed := f.read(f.note) + "- [ ] Synced in\n"
	f.write(f.note, changed)
	f.refused(Undo(token))
	equal(t, f.read(f.note), changed)
	first := f.done(f.inbox.Delete(f.id("Parent", 0)))
	f.done(f.inbox.SetDone(f.id("Same", 0), true))
	f.refused(Undo(first))
}

func TestClear(t *testing.T) {
	f := setUp(t)
	if f.done(f.inbox.Clear("")) == "" {
		t.Fatal("no token")
	}
	equal(t, f.read(f.note), strings.Replace(sampleNote, "- [x] Finished [[Some/Note|Note]] #claude\n\t- [ ] Loose end\n", "", 1))
	equal(t, f.done(f.inbox.Clear("")), "")
}

func TestClearByTag(t *testing.T) {
	f := setUp(t)
	f.write(f.note, "- [x] A #Home\n- [x] B\n\t- [x] C #home\n- [x] D #homely\n- [ ] E #home\n- [x] F #work\n")
	found, err := f.inbox.Snapshot(today)
	f.ok(err)
	equal(t, []any{found.Completed, found.DoneTags}, []any{4, []string{"home", "homely", "work"}})
	equal(t, f.done(f.inbox.Clear("nope")), "")
	f.done(f.inbox.Clear("#HOME"))
	equal(t, f.read(f.note), "- [x] D #homely\n- [ ] E #home\n- [x] F #work\n")
}

func TestKeepsWindowsLineEndingsAndMode(t *testing.T) {
	f := setUp(t)
	windows := func(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }
	f.write(f.note, windows(sampleNote))
	f.ok(os.Chmod(f.note, 0o640))
	f.done(f.inbox.SetDone(f.id("Old task", 0), true))
	equal(t, f.read(f.note), windows(strings.Replace(sampleNote, "[ ] Old", "[x] Old", 1)))
	if info, err := os.Stat(f.note); err != nil || filepath.Separator == '/' && info.Mode().Perm() != 0o640 {
		t.Fatal(info, err)
	}
	left, err := filepath.Glob(filepath.Join(filepath.Dir(f.note), ".*"))
	f.ok(err)
	equal(t, len(left), 0)
}

func TestRetriesWhenTheNoteChangesMidEdit(t *testing.T) {
	f := setUp(t)
	id := f.id("Old task", 0)
	real, calls := readText, 0
	t.Cleanup(func() { readText = real })
	readText = func(path string) (string, error) {
		if calls++; calls == 2 {
			f.write(f.note, sampleNote+"- [ ] Synced in\n")
		}
		return real(path)
	}
	f.done(f.inbox.SetDone(id, true))
	f.has(f.read(f.note), "- [x] Old task", "Synced in")
}

func TestLeavesANoteThatIsNotTextAlone(t *testing.T) {
	f := setUp(t)
	f.write(f.note, "- [ ] caf\xe9\n")
	_, err := f.inbox.Add("x", today)
	f.refused(err)
	if f.read(f.note) != "- [ ] caf\xe9\n" {
		t.Fatal("the note was changed")
	}
}

func TestMissingInbox(t *testing.T) {
	f := setUp(t)
	f.ok(os.Remove(f.note))
	_, err := f.inbox.Add("x", today)
	f.refused(err)
	_, err = f.inbox.Snapshot(today)
	f.refused(err)
}

func TestIndentCountsTabs(t *testing.T) {
	for line, want := range map[string]int{"x": 0, "\tx": 4, "  \tx": 4, "    \tx": 8, "  x": 2} {
		equal(t, indentOf(line), want)
	}
	equal(t, headingDate("## 2026-13-45 Bad"), time.Time{})
}
