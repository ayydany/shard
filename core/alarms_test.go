package core

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAlarmTime(t *testing.T) {
	for text, want := range map[string]string{
		"Call the bank 15:30": "15:30", "9:05 dentist": "09:05", "Lunch (12:30)": "12:30", "Meet 14:00-15:00": "14:00", "at 23:59.": "23:59",
		"Call at 3:30pm": "15:30", "Call at 12:15 AM": "00:15", "às 18:45, no café": "18:45",
		"No time": "", "Costs 16,12 €": "", "Video 1:02:33": "", "Port a:80:80": "", "Ratio 3:2": "", "25:10": "", "v1.12:30": "", "2026-12:30": ""} {
		got := ""
		if hour, minute, found := alarmTime(text); found {
			got = fmt.Sprintf("%02d:%02d", hour, minute)
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

// at is a moment on the test's today, in local time.
func at(clock string) time.Time {
	moment, err := time.ParseInLocation(isoDate+" 15:04", "2026-12-26 "+clock, time.Local)
	if err != nil {
		panic(err)
	}
	return moment
}

func (f fixture) rings(now time.Time, want ...string) []Alarm {
	f.Helper()
	due, err := TakeAlarms(f.vault, now)
	f.ok(err)
	got := []string{}
	for _, alarm := range due {
		_, text, err := alarm.Text(f.vault)
		f.ok(err)
		got = append(got, text)
	}
	equal(f, got, append([]string{}, want...))
	return due
}

func setUpAlarms(t *testing.T) fixture {
	f := setUp(t)
	f.write(f.note, strings.Join([]string{"## 2026-12-25 Friday", "- [ ] Yesterday 10:00",
		"## 2026-12-26 Saturday", "- [ ] Early 08:00", "- [ ] Bank 15:30", "- [x] Ticked 15:30", "- [ ] Trip", "\t- [ ] Train 16:10",
		"## 2026-12-27 Sunday", "- [ ] Tomorrow 15:30", "# Other", "- [ ] No day 15:30", ""}, "\n"))
	return f
}

func TestAlarmsRingOnceOnTheirDay(t *testing.T) {
	f := setUpAlarms(t)
	f.rings(at("15:29")) // The first look never rings for what was already past.
	due := f.rings(at("15:30"), "Bank 15:30")
	title, _, err := due[0].Text(f.vault)
	f.ok(err)
	equal(t, title, "Task for 15:30")
	f.rings(at("15:30"))
	f.done(f.inbox.Add("Noted afterwards 15:00", today))
	f.rings(at("15:31"))
	f.rings(at("16:20"), "Train 16:10")
}

func TestAlarmsThatPassedDuringSleepRingLate(t *testing.T) {
	f := setUpAlarms(t)
	f.rings(at("15:00").AddDate(0, 0, -1))
	f.rings(at("15:45"), "Early 08:00", "Bank 15:30")
}

func TestSnooze(t *testing.T) {
	f := setUpAlarms(t)
	f.rings(at("15:29"))
	bank := f.rings(at("15:30"), "Bank 15:30")[0]
	f.ok(bank.Snooze(at("15:31")))
	f.rings(at("15:40"))
	f.rings(at("15:41"), "Bank 15:30")
	f.rings(at("15:42"))
	f.done(f.inbox.SetDone(bank.ID, true))
	title, text, err := bank.Text(f.vault)
	f.ok(err)
	equal(t, title+text, "")
}

func TestAlarmsFollowTheProfile(t *testing.T) {
	f := setUpAlarms(t)
	f.done(OpenInbox(f.vault, "work").Add("Deploy 15:30", today))
	f.rings(at("15:29"))
	f.ok(ChooseProfile("work"))
	f.rings(at("15:30"), "Deploy 15:30")
}
