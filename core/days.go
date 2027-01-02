package core

import (
	"fmt"
	"strings"
	"time"
)

// Dates are midnight in UTC, so that days always have 24 hours. Names are in
// English, whatever the system language, because the vault's headings and file
// names are.

const isoDate = "2006-01-02"

var near = []struct {
	days int
	name string
}{{-1, "Yesterday"}, {0, "Today"}, {1, "Tomorrow"}}

// DateOf is the calendar day of a moment, where that moment was read.
func DateOf(moment time.Time) time.Time {
	year, month, day := moment.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func addDays(date time.Time, days int) time.Time { return date.AddDate(0, 0, days) }

// DayLabel is how a date is shown: Today, or Mon 28 Dec.
func DayLabel(date, today time.Time) string {
	for _, day := range near {
		if date.Equal(addDays(today, day.days)) {
			return day.name
		}
	}
	return date.Format("Mon 2 Jan")
}

// ParseDay reads a date as it is typed.
func ParseDay(value string, today time.Time) (time.Time, error) {
	value = strings.ToLower(trim(value))
	for _, day := range near {
		if value == strings.ToLower(day.name) {
			return addDays(today, day.days), nil
		}
	}
	for ahead := 1; ahead <= 7; ahead++ {
		if date := addDays(today, ahead); value == strings.ToLower(date.Weekday().String()) {
			return date, nil
		}
	}
	date, err := time.Parse(isoDate, value)
	if err != nil {
		return date, Problem("Use today, tomorrow, a weekday or a date like 2026-12-31.")
	}
	return date, nil
}

func amount(count int, thing string) string {
	switch count {
	case 0:
		return fmt.Sprintf("No %ss", thing)
	case 1:
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", count, thing)
}
