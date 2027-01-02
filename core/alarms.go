package core

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A task with a time in its text, such as `Call the bank 15:30`, has an alarm at
// that time on its day.

// SnoozeTime is how long an alarm stays quiet after Snooze.
const SnoozeTime = 10 * time.Minute

// Answer is what someone did with an alarm. It is empty when they closed it.
type Answer string

// The two buttons of an alarm.
const (
	AnswerDone   Answer = "done"
	AnswerSnooze Answer = "snooze"
)

var clockTime = regexp.MustCompile(`(?i)(?:^|[^` + word + `:.,/-])([01]?\d|2[0-3]):([0-5]\d)(?:\s?([ap])m)?(?:$|[^` + word + `:])`)

// alarmTime returns the first time in a text, as written on a 24-hour clock.
func alarmTime(text string) (hour, minute int, found bool) {
	part := clockTime.FindStringSubmatch(text)
	if part == nil {
		return 0, 0, false
	}
	hour, _ = strconv.Atoi(part[1])
	minute, _ = strconv.Atoi(part[2])
	if half := strings.ToLower(part[3]); half != "" && hour <= 12 {
		hour %= 12
		if half == "p" {
			hour += 12
		}
	}
	return hour, minute, true
}

// Alarm points at a task whose time has come.
type Alarm struct {
	Inbox string `json:"inbox"`
	ID    string `json:"id"`
}

type snoozed struct {
	Alarm
	Until float64 `json:"until"`
}

// alarmState has the last time that alarms were looked for. Only times after it
// ring, so each rings once, and one that passed during sleep still rings late.
type alarmState struct {
	Checked float64   `json:"checked"`
	Snoozed []snoozed `json:"snoozed"`
}

// changeAlarms holds a lock, because the widget and the window both look for
// alarms and only one of them may get each.
func changeAlarms(change func(state *alarmState) error) error {
	return withLock("alarms", func() error {
		file, err := statePath("alarms.json")
		if err != nil {
			return err
		}
		var state alarmState
		if data, err := os.ReadFile(file); err != nil || json.Unmarshal(data, &state) != nil {
			state = alarmState{}
		}
		if err := change(&state); err != nil {
			return err
		}
		data, err := Encode(state)
		if err != nil {
			return err
		}
		return writeText(file, string(data))
	})
}

// TakeAlarms returns the alarms that should ring now, each only once. now is the
// local time.
func TakeAlarms(vault string, now time.Time) ([]Alarm, error) {
	var due []Alarm
	err := changeAlarms(func(state *alarmState) error {
		due = nil
		since := moment(state.Checked)
		if state.Checked == 0 || since.After(now) {
			since = now
		}
		for _, name := range shownInboxes() {
			snapshot, err := OpenInbox(vault, name).Snapshot(DateOf(now))
			if err != nil {
				return err
			}
			var look func(tasks []TaskView)
			look = func(tasks []TaskView) {
				for _, task := range tasks {
					if task.Done {
						continue
					}
					look(task.Children)
					hour, minute, found := alarmTime(task.Plain)
					if !found {
						continue
					}
					at := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
					if at.After(since) && !at.After(now) {
						due = append(due, Alarm{name, task.ID})
					}
				}
			}
			for _, group := range snapshot.Groups {
				look(slices.DeleteFunc(group.Tasks, func(task TaskView) bool { return task.Date != now.Format(isoDate) }))
			}
		}
		state.Snoozed = slices.DeleteFunc(state.Snoozed, func(item snoozed) bool {
			over := item.Until <= seconds(now)
			if over && !slices.Contains(due, item.Alarm) {
				due = append(due, item.Alarm)
			}
			return over
		})
		state.Checked = seconds(now)
		return nil
	})
	return due, err
}

// Snooze makes an alarm ring again in a while.
func (a Alarm) Snooze(now time.Time) error {
	return changeAlarms(func(state *alarmState) error {
		state.Snoozed = slices.DeleteFunc(state.Snoozed, func(item snoozed) bool { return item.Alarm == a })
		state.Snoozed = append(state.Snoozed, snoozed{a, seconds(now.Add(SnoozeTime))})
		return nil
	})
}

// Text is what an alarm says. It is empty when the task is done or gone, and
// there is nothing left to ring for.
func (a Alarm) Text(vault string) (title, text string, err error) {
	task, err := OpenInbox(vault, a.Inbox).Task(a.ID)
	if _, gone := err.(Problem); gone {
		return "", "", nil
	}
	if err != nil || task.Done {
		return "", "", err
	}
	text = render(task.Text, vault).Plain
	title = "Task"
	if hour, minute, found := alarmTime(text); found {
		title = time.Date(0, 1, 1, hour, minute, 0, 0, time.UTC).Format("Task for 15:04")
	}
	return title, text, nil
}

// shownInboxes are the ones in this machine's profile, going by what Obsidian
// last said.
func shownInboxes() []string {
	choice := profileChoice()
	if choice == followLaunchpad {
		choice = lastProfile()
	}
	return profiles[choice].inboxes
}
