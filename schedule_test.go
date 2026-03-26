package main

import (
	"testing"
	"time"
)

func date(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestMondayOf(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{"monday itself", "2026-03-23", "2026-03-23"},
		{"tuesday", "2026-03-24", "2026-03-23"},
		{"wednesday", "2026-03-25", "2026-03-23"},
		{"saturday", "2026-03-28", "2026-03-23"},
		{"sunday", "2026-03-29", "2026-03-23"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mondayOf(date(tt.input))
			if got != date(tt.expect) {
				t.Errorf("mondayOf(%s) = %s, want %s", tt.input, got.Format("2006-01-02"), tt.expect)
			}
		})
	}
}

func TestFindDuty(t *testing.T) {
	rows := []scheduleRow{
		{date: date("2026-03-16"), people: []string{"Małgorzata Kufel", "Michał Rudowicz"}},
		{date: date("2026-03-23"), people: nil},
		{date: date("2026-03-30"), people: []string{"Andrii Stelmashchuk"}},
	}

	tests := []struct {
		name       string
		now        string
		wantPeople []string
		wantWeek   string
	}{
		{"two people on monday", "2026-03-16", []string{"Małgorzata Kufel", "Michał Rudowicz"}, "2026-03-16"},
		{"one person on monday", "2026-03-30", []string{"Andrii Stelmashchuk"}, "2026-03-30"},
		{"one person mid-week", "2026-04-01", []string{"Andrii Stelmashchuk"}, "2026-03-30"},
		{"nobody assigned", "2026-03-25", nil, "2026-03-23"},
		{"no matching row", "2026-04-13", nil, "2026-04-13"},
		{"sunday maps to previous monday", "2026-03-29", nil, "2026-03-23"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			people, weekStart := findDuty(rows, date(tt.now))
			if weekStart != tt.wantWeek {
				t.Errorf("weekStart = %s, want %s", weekStart, tt.wantWeek)
			}
			if len(people) != len(tt.wantPeople) {
				t.Errorf("people = %v, want %v", people, tt.wantPeople)
				return
			}
			for i := range people {
				if people[i] != tt.wantPeople[i] {
					t.Errorf("people[%d] = %s, want %s", i, people[i], tt.wantPeople[i])
				}
			}
		})
	}
}
