package main

import "time"

type scheduleRow struct {
	date   time.Time
	people []string
}

// mondayOf returns the Monday of the ISO week containing t.
func mondayOf(t time.Time) time.Time {
	offset := int(time.Monday - t.Weekday())
	if offset > 0 {
		offset -= 7 // Sunday (0) → offset becomes -6 → previous Monday
	}
	y, m, d := t.AddDate(0, 0, offset).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// findDuty finds the row matching the Monday of the week containing now.
// Returns the people and the Monday date string. If no match, returns nil people.
func findDuty(rows []scheduleRow, now time.Time) (people []string, weekStart string) {
	monday := mondayOf(now)
	weekStart = monday.Format("2006-01-02")
	for _, r := range rows {
		if r.date.Equal(monday) {
			return r.people, weekStart
		}
	}
	return nil, weekStart
}
