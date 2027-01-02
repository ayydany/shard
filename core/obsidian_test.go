package core

import (
	"strings"
	"testing"
	"time"
)

const foundFacts = `{"reminders": [{"text": "**Yuki** backup due", "type": "warning", "key": "b"}, {"text": "IUC overdue", "type": "danger", "key": "a"}],
	"profile": "work", "briefing": {"heading": "Hi", "memory": "See [[A|b]]", "fact": "", "focus": null}}`

// fakeObsidian answers with facts, or as if it was closed when there are none.
func fakeObsidian(f fixture, answer *string, calls *int) Obsidian {
	return Obsidian{f.vault, func(string) ([]byte, error) {
		*calls++
		if *answer == "" {
			return nil, Problem("Obsidian is closed.")
		}
		return []byte(*answer), nil
	}}
}

func TestObsidianCachesAndSurvivesBeingClosed(t *testing.T) {
	f := setUp(t)
	answer, calls := foundFacts, 0
	obsidian := fakeObsidian(f, &answer, &calls)
	load := func(at int64) Facts {
		facts, err := obsidian.Load(300, time.Unix(at, 0))
		f.ok(err)
		return facts
	}
	first := load(1000)
	load(1200)
	equal(t, calls, 1)
	equal(t, []string{first.Reminders[0].Plain, first.Reminders[1].Plain}, []string{"IUC overdue", "Yuki backup due"})
	answer = ""
	later := load(1400)
	load(1410)
	equal(t, calls, 2)
	load(1440)
	equal(t, calls, 3)
	equal(t, []any{later.Error, len(later.Reminders), later.Profile}, []any{"Obsidian is closed.", 2, "work"})
	if later.Checked == "" || first.Checked != "" {
		t.Fatal(first.Checked, later.Checked)
	}
}

func TestTheBriefingIsOnlyForToday(t *testing.T) {
	f := setUp(t)
	answer, calls := foundFacts, 0
	obsidian := fakeObsidian(f, &answer, &calls)
	noon := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	facts, err := obsidian.Load(300, noon)
	f.ok(err)
	equal(t, []any{len(facts.Briefing), facts.Briefing["memory"].Plain}, []any{2, "See b"})
	answer = ""
	for hours, want := range map[int]int{1: 2, 24: 0} {
		facts, err = obsidian.Load(300, noon.Add(time.Duration(hours)*time.Hour))
		f.ok(err)
		equal(t, len(facts.Briefing), want)
	}
}

func TestReadsTheCommandOutput(t *testing.T) {
	f := setUp(t)
	answer, err := readAnswer("=> [{\"text\": \"a => b\"}]\n", "")
	f.ok(err)
	equal(t, strings.TrimSpace(string(answer)), `[{"text": "a => b"}]`)
	for _, bad := range []string{"The CLI is unable to find Obsidian. Please", "Error: cJS is not defined", "=> undefined"} {
		_, err := readAnswer(bad, "")
		f.refused(err)
	}
}

func TestDismissQuotesTheKey(t *testing.T) {
	f := setUp(t)
	asked := ""
	obsidian := Obsidian{f.vault, func(code string) ([]byte, error) {
		asked = code
		return []byte(" false\n"), nil
	}}
	f.refused(obsidian.Dismiss(`x"); evil("`))
	f.has(asked, `=== "x\"); evil(\""`)
}
