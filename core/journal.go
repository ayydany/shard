package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	journalHeading = "## What Happened Today"
	daysShown      = 4
)

var (
	formatToken  = regexp.MustCompile(`\[([^\]]*)\]|YYYY|MMMM|MMM|MM|DD|dddd|ddd|HH|mm|ss|[A-Za-z]`)
	placeholder  = regexp.MustCompile(`\{\{\s*(date|time|title)([+-]\d+)?(d)?(?::([^}]+))?\s*\}\}`)
	emptyLine    = regexp.MustCompile(`\n[` + spaces + `]*\n`)
	endsSection  = regexp.MustCompile(`^(?:##[` + spaces + `]|---[` + spaces + `]*$)`)
	needsEscape  = regexp.MustCompile(`^(?:#{1,6} |---)`)
	momentLayout = map[string]string{"YYYY": "2006", "MMMM": "January", "MMM": "Jan", "MM": "01", "DD": "02",
		"dddd": "Monday", "ddd": "Mon", "HH": "15", "mm": "04", "ss": "05"}
)

// formatMoment knows the parts of Moment's date format that the vault uses.
// Anything else is refused, because a wrong file name would create a second
// daily note.
func formatMoment(when time.Time, pattern string) (string, error) {
	var problem error
	out := formatToken.ReplaceAllStringFunc(pattern, func(found string) string {
		if found[0] == '[' {
			return found[1 : len(found)-1]
		}
		if layout, ok := momentLayout[found]; ok {
			return when.Format(layout)
		}
		if found != "T" && problem == nil {
			problem = Problemf("The daily note format uses '%s', which Shard doesn't know.", found)
		}
		return found
	})
	return out, problem
}

// Journal is the "What Happened Today" section of the daily notes.
type Journal struct {
	vault    string
	settings struct {
		Format   string `json:"format"`
		Folder   string `json:"folder"`
		Template string `json:"template"`
	}
}

// OpenJournal reads where Obsidian keeps the daily notes.
func OpenJournal(vault string) Journal {
	journal := Journal{vault: vault}
	if data, err := os.ReadFile(filepath.Join(vault, ".obsidian/daily-notes.json")); err == nil {
		_ = json.Unmarshal(data, &journal.settings)
	}
	if journal.settings.Format == "" {
		journal.settings.Format = "YYYY-MM-DD"
	}
	return journal
}

func (j Journal) note(date time.Time) (string, error) {
	name, err := formatMoment(date, j.settings.Format)
	return strings.TrimLeft(j.settings.Folder+"/"+name+".md", "/"), err
}

func (j Journal) newNote(date time.Time) (string, error) {
	template := j.settings.Template
	if template == "" {
		return "", Problem("There is no daily note yet, and no template to make one from.")
	}
	text, err := readText(filepath.Join(j.vault, strings.TrimSuffix(template, ".md")+".md"))
	if missing(err) {
		return "", Problemf("The daily note template '%s' was not found.", template)
	}
	if err != nil {
		return "", err
	}
	if strings.Contains(text, "<%") {
		return "", Problem("The daily note template needs Templater. Create today's note in Obsidian first.")
	}
	name, err := j.note(date)
	if err != nil {
		return "", err
	}
	clock := time.Now()
	now := date.Add(time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute + time.Duration(clock.Second())*time.Second)
	var problems []error
	text = placeholder.ReplaceAllStringFunc(text, func(found string) string {
		part := placeholder.FindStringSubmatch(found)
		if part[1] == "title" {
			return strings.TrimSuffix(filepath.Base(name), ".md")
		}
		pattern := part[4]
		if pattern == "" {
			pattern = "YYYY-MM-DD"
			if part[1] == "time" {
				pattern = "HH:mm"
			}
		}
		days, _ := strconv.Atoi(part[2])
		out, err := formatMoment(addDays(now, days), pattern)
		problems = append(problems, err)
		return out
	})
	return text, errors.Join(problems...)
}

func paragraphs(text string) []string {
	found := []string{}
	for _, part := range emptyLine.Split(text, -1) {
		if !blank(part) {
			found = append(found, part)
		}
	}
	return found
}

// Add puts text at the end of a day's section, and makes the note when needed.
func (j Journal) Add(text string, date time.Time) error {
	added := paragraphs(text)
	if len(added) == 0 {
		return Problem("Write something to add first.")
	}
	for i, part := range added {
		added[i] = oneLine(part)
		// Either of these at the start of a line would end the section.
		if needsEscape.MatchString(added[i]) {
			added[i] = `\` + added[i]
		}
	}
	note, err := j.note(date)
	if err != nil {
		return err
	}
	path := filepath.Join(j.vault, note)
	err = withLock("vault", func() error {
		if _, err := os.Stat(path); !missing(err) {
			return err
		}
		text, err := j.newNote(date)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return writeText(path, text)
	})
	if err != nil {
		return err
	}
	return editNote(path, func(before string) (string, error) {
		lines, newline := splitNote(before)
		start, end := journalSection(lines)
		if start < 0 {
			return "", Problemf("%s has no '%s' heading.", filepath.Base(path), journalHeading[3:])
		}
		body := trimEnd(lines[start+1 : end])
		for _, part := range added {
			body = join(body, []string{"", part})
		}
		return strings.Join(join(lines[:start+1], body, []string{""}, lines[end:]), newline), nil
	})
}

// JournalDay is what was written on one day. URL is nil without a note.
type JournalDay struct {
	Date       string   `json:"date"`
	Label      string   `json:"label"`
	URL        *string  `json:"url"`
	Paragraphs []string `json:"paragraphs"`
}

// Snapshot is the last few days, today first.
func (j Journal) Snapshot(today time.Time) ([]JournalDay, error) {
	shown := []JournalDay{}
	for ago := range daysShown {
		date := addDays(today, -ago)
		note, err := j.note(date)
		if err != nil {
			return nil, err
		}
		day := JournalDay{Date: date.Format(isoDate), Label: DayLabel(date, today), Paragraphs: []string{}}
		text, err := readText(filepath.Join(j.vault, note))
		if err != nil && !missing(err) {
			return nil, err
		}
		if err == nil {
			url := noteURL(j.vault, note)
			day.URL = &url
			lines := plainLines(text)
			if start, end := journalSection(lines); start >= 0 {
				for _, part := range paragraphs(strings.Join(lines[start+1:end], "\n")) {
					day.Paragraphs = append(day.Paragraphs, render(part, j.vault).HTML)
				}
			}
		}
		shown = append(shown, day)
	}
	return shown, nil
}

// journalSection is the same section that the vault's AttentionModel checks for
// an entry. start is -1 without one.
func journalSection(lines []string) (start, end int) {
	start = -1
	for i, line := range lines {
		if start < 0 {
			if strings.EqualFold(trim(line), journalHeading) {
				start = i
			}
		} else if endsSection.MatchString(line) {
			return start, i
		}
	}
	return start, len(lines)
}
