package core

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const template = `---
title: {{date:YYYY-MM-DD, dddd}}
date_created: {{date:YYYY-MM-DDTHH:mm:ss}}
---

# {{date:YYYY-MM-DD, dddd}}

> [[{{date-1d:YYYY-MM-DD dddd}}|Yesterday]] [[{{date+1d:YYYY-MM-DD dddd}}|Tomorrow]]

## What Happened Today



---

` + "```dataviewjs\nawait dv.view(\"x\")\n```\n"

func (f fixture) journalFormat(format string) Journal {
	f.write(filepath.Join(f.vault, ".obsidian/daily-notes.json"),
		`{"format": "`+format+`", "folder": "40 Chronology", "template": "Template.md"}`)
	return OpenJournal(f.vault)
}

func setUpJournal(t *testing.T) (f fixture, journal Journal, day string) {
	f = setUp(t)
	f.write(filepath.Join(f.vault, "Template.md"), template)
	return f, f.journalFormat("YYYY/MM MMMM/YYYY-MM-DD dddd"),
		filepath.Join(f.vault, "40 Chronology/2026/12 December/2026-12-26 Saturday.md")
}

func TestJournalCreatesTheNoteThenAddsParagraphs(t *testing.T) {
	f, journal, day := setUpJournal(t)
	f.ok(journal.Add("Went  for a\nwalk", today))
	text := f.read(day)
	f.has(text, "title: 2026-12-26, Saturday\n", "[[2026-12-25 Friday|Yesterday]] [[2026-12-27 Sunday|Tomorrow]]",
		"## What Happened Today\n\nWent for a walk\n\n---\n")
	if !regexp.MustCompile(`date_created: 2026-12-26T\d\d:\d\d:\d\d\n`).MatchString(text) || strings.Contains(text, "{{") {
		t.Fatal(text)
	}
	f.ok(journal.Add("Second\n\n--- third", today))
	f.has(f.read(day), "Went for a walk\n\nSecond\n\n\\--- third\n\n---\n\n```dataviewjs")
}

func TestJournalSnapshot(t *testing.T) {
	f, journal, _ := setUpJournal(t)
	f.ok(journal.Add("A [[Place]]", addDays(today, -1)))
	days, err := journal.Snapshot(today)
	f.ok(err)
	labels := []string{}
	for _, day := range days {
		labels = append(labels, day.Label)
	}
	equal(t, labels, []string{"Today", "Yesterday", "Thu 24 Dec", "Wed 23 Dec"})
	if days[0].URL != nil || len(days[0].Paragraphs) != 0 {
		t.Fatal(days[0])
	}
	f.has(days[1].Paragraphs[0], ">Place</a>")
}

func TestJournalRefusesWhatItCannotDoSafely(t *testing.T) {
	f, journal, day := setUpJournal(t)
	f.refused(f.journalFormat("gggg-[W]ww").Add("x", today))
	f.refused(journal.Add(" \n ", today))
	f.write(filepath.Join(f.vault, "Template.md"), "<% tp.date.now() %>")
	f.refused(journal.Add("x", today))
	if _, err := os.Stat(day); !missing(err) {
		t.Fatal("the note was made")
	}
	f.write(day, "# No section\n")
	f.refused(journal.Add("x", today))
	equal(t, f.read(day), "# No section\n")
}
