package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Obsidian knows what only the running app does: its reminders, Launchpad's daily
// briefing, and this device's Launchpad profile.
//
// Their rules live in the vault's own models, so this asks for the results
// instead of repeating them. The last answer is kept for when Obsidian is closed.
type Obsidian struct {
	vault string
	ask   func(code string) ([]byte, error)
}

// OpenObsidian does not start the app. Nothing here does.
func OpenObsidian(vault string) Obsidian {
	return Obsidian{vault, func(code string) ([]byte, error) { return askObsidian(vault, code) }}
}

var levels = []string{"danger", "warning", "info"}

const (
	retry = 30 // seconds to wait after a failed attempt

	loadReminders = `
const { AttentionModel } = await cJS();
const dv = app.plugins.plugins.dataview.localApi("10 Operations/Data/Notification Data.md", null, null);
const { notifications } = await AttentionModel.load(dv);
`
	// The briefing is a nicety, so its failure must not cost the reminders.
	loadFacts = loadReminders + `
const profile = localStorage.getItem("vault-profile");
let briefing = null;
try {
    const { DailyBriefing, GamingModel, PersonalLaunchpadModel } = await cJS();
    const now = dv.date("now");
    const prepared = PersonalLaunchpadModel.prepare(dv, { now });
    const gaming = await GamingModel.load(dv, { now, pages: prepared.games });
    const { heading, memory, focus, fact } = await DailyBriefing.load(dv, { now, gaming, prepared });
    briefing = { heading, memory, focus, fact };
} catch (error) { console.warn("Shard: no briefing", error); }
return JSON.stringify({ reminders: notifications, profile, briefing });
`
)

func askObsidian(vault, code string) ([]byte, error) {
	command, err := exec.LookPath("obsidian")
	if err != nil {
		command = filepath.Join(Home(), ".local/bin/obsidian")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	run := exec.CommandContext(ctx, command, "vault="+filepath.Base(vault), "eval", "code="+code)
	var stdout, stderr bytes.Buffer
	run.Stdout, run.Stderr = &stdout, &stderr
	// A child that keeps the pipes open must not keep this waiting.
	run.WaitDelay = time.Second
	err = run.Run()
	if _, exited := err.(*exec.ExitError); ctx.Err() != nil || err != nil && !exited {
		return nil, Problem("Obsidian did not answer.")
	}
	return readAnswer(stdout.String(), stderr.String())
}

func readAnswer(stdout, stderr string) ([]byte, error) {
	if strings.Contains(stdout+stderr, "unable to find Obsidian") {
		return nil, Problem("Obsidian is closed.")
	}
	_, answer, found := strings.Cut(stdout, "=>")
	if !found || !json.Valid([]byte(answer)) {
		return nil, Problem("Obsidian could not work out your reminders.")
	}
	return []byte(answer), nil
}

type facts struct {
	Reminders []struct {
		Key  any    `json:"key"`
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"reminders"`
	Profile  string         `json:"profile"`
	Briefing map[string]any `json:"briefing"`
}

type cachedFacts struct {
	facts
	Time  float64 `json:"time"`
	Tried float64 `json:"tried"`
	Error string  `json:"error"`
}

// Reminder is one of the vault's own. Key is what dismisses it.
type Reminder struct {
	Key   any
	Level string
	Rendered
}

// Facts is what Obsidian last said. Error is set when that was an earlier time,
// and Checked then says when.
type Facts struct {
	Briefing  map[string]Rendered
	Profile   string
	Reminders []Reminder
	Error     string
	Checked   string
}

func seconds(moment time.Time) float64 { return float64(moment.UnixNano()) / 1e9 }

func moment(seconds float64) time.Time { return time.Unix(0, int64(seconds*1e9)) }

func readFacts(file string) cachedFacts {
	var cached cachedFacts
	if data, err := os.ReadFile(file); err != nil || json.Unmarshal(data, &cached) != nil {
		return cachedFacts{}
	}
	return cached
}

// launchpadProfile is Launchpad's own rule.
func (c cachedFacts) launchpadProfile() string {
	if c.Profile == "work" {
		return "work"
	}
	return "personal"
}

// lastProfile does not ask Obsidian.
func lastProfile() string {
	file, err := statePath("obsidian.json")
	if err != nil {
		return "personal"
	}
	return readFacts(file).launchpadProfile()
}

// Load asks Obsidian again when the last answer is older than maxAge seconds.
func (o Obsidian) Load(maxAge float64, now time.Time) (Facts, error) {
	file, err := statePath("obsidian.json")
	if err != nil {
		return Facts{}, err
	}
	cached := readFacts(file)
	wait := maxAge
	if cached.Error != "" {
		wait = retry
	}
	if since := seconds(now) - cached.Tried; since < 0 || since >= wait {
		cached.Tried = seconds(now)
		var fresh facts
		answer, err := o.ask(loadFacts)
		if err == nil && json.Unmarshal(answer, &fresh) != nil {
			err = Problem("Obsidian could not work out your reminders.")
		}
		if err != nil {
			cached.Error = err.Error()
		} else {
			cached.facts, cached.Time, cached.Error = fresh, seconds(now), ""
		}
		data, err := Encode(cached)
		if err != nil {
			return Facts{}, err
		}
		if err := writeText(file, string(data)); err != nil {
			return Facts{}, err
		}
	}

	out := Facts{Briefing: map[string]Rendered{}, Profile: cached.launchpadProfile(), Error: cached.Error}
	for _, item := range cached.Reminders {
		level := item.Type
		if !slices.Contains(levels, level) {
			level = "info"
		}
		out.Reminders = append(out.Reminders, Reminder{item.Key, level, render(item.Text, o.vault)})
	}
	slices.SortStableFunc(out.Reminders, func(a, b Reminder) int {
		return slices.Index(levels, a.Level) - slices.Index(levels, b.Level)
	})
	// Yesterday's memory is no use today.
	if cached.Time != 0 && DateOf(moment(cached.Time)).Equal(DateOf(now.Local())) {
		for key, value := range cached.Briefing {
			if text, ok := value.(string); ok && text != "" {
				out.Briefing[key] = render(text, o.vault)
			}
		}
	}
	// Only told when it matters, so an unchanged answer stays identical.
	if cached.Error != "" && cached.Time != 0 {
		out.Checked = moment(cached.Time).Format("Mon 15:04")
	}
	return out, nil
}

// Forget makes the next Load ask again.
func (o Obsidian) Forget() error {
	file, err := statePath("obsidian.json")
	if err != nil {
		return err
	}
	if err := os.Remove(file); !missing(err) {
		return err
	}
	return nil
}

// Dismiss goes through the vault's AttentionModel.
func (o Obsidian) Dismiss(key string) error {
	quoted, err := json.Marshal(key)
	if err != nil {
		return err
	}
	answer, err := o.ask(loadReminders + fmt.Sprintf(`
const item = notifications.find(entry => entry.key === %s);
if (item) await AttentionModel.dismiss(item);
return JSON.stringify(Boolean(item));
`, quoted))
	if err != nil {
		return err
	}
	if string(bytes.TrimSpace(answer)) != "true" {
		return Problem("That reminder is already gone.")
	}
	return o.Forget()
}
