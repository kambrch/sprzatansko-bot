package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func date(s string) time.Time {
	t, err := time.Parse(dateLayout, s)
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
				t.Errorf("mondayOf(%s) = %s, want %s", tt.input, got.Format(dateLayout), tt.expect)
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

func TestFormatDutyMessage(t *testing.T) {
	tests := []struct {
		name      string
		people    []string
		weekStart string
		want      string
	}{
		{
			"two people",
			[]string{"Alice", "Bob"},
			"2026-03-23",
			"Dyżurni na tydzień zaczynający się od 2026-03-23:\nAlice\nBob",
		},
		{
			"one person",
			[]string{"Alice"},
			"2026-03-23",
			"Dyżurni na tydzień zaczynający się od 2026-03-23:\nAlice",
		},
		{
			"unassigned nil",
			nil,
			"2026-03-23",
			"Brak dyżurnych na tydzień zaczynający się od 2026-03-23.",
		},
		{
			"unassigned empty slice",
			[]string{},
			"2026-03-23",
			"Brak dyżurnych na tydzień zaczynający się od 2026-03-23.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatDutyMessage(tt.people, tt.weekStart)
			if got != tt.want {
				t.Errorf("FormatDutyMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseRows(t *testing.T) {
	values := [][]string{
		{"Tydzień zaczynający się od", "Osoba 1", "Osoba 2"},
		{"2026-03-23", "", ""},
		{"2026-03-30", "Andrii Stelmashchuk", ""},
		{"2026-04-06", "Kinga Knapik", "Martyna Sabat"},
		{"not-a-date", "Someone", ""},
		{},
	}
	rows := parseRows(values)
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3 (unparseable date row and empty row should be skipped)", len(rows))
	}
	if len(rows[0].people) != 0 {
		t.Errorf("row 0 people = %v, want empty", rows[0].people)
	}
	if len(rows[1].people) != 1 || rows[1].people[0] != "Andrii Stelmashchuk" {
		t.Errorf("row 1 people = %v, want [Andrii Stelmashchuk]", rows[1].people)
	}
	if len(rows[2].people) != 2 {
		t.Errorf("row 2 people = %v, want 2 people", rows[2].people)
	}
}

func TestGetDutyForWeek_HappyPath(t *testing.T) {
	resp := sheetsResponse{
		Values: [][]string{
			{"Header", "Osoba 1", "Osoba 2"},
			{"2026-03-23", "Alice", "Bob"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	people, weekStart, err := getDutyForWeek(srv.URL, "sheet-id", "api-key", date("2026-03-25"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if weekStart != "2026-03-23" {
		t.Errorf("weekStart = %s, want 2026-03-23", weekStart)
	}
	if len(people) != 2 || people[0] != "Alice" || people[1] != "Bob" {
		t.Errorf("people = %v, want [Alice Bob]", people)
	}
}

func TestGetDutyForWeek_Errors(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantInErr   string
		wantNoSheet bool
	}{
		{"HTTP 403", http.StatusForbidden, `{"error": "API key not valid"}`, "sheets API error", false},
		{"HTTP 404", http.StatusNotFound, `{"error": "Spreadsheet not found"}`, "no sheet found for year", true},
		{"HTTP 400", http.StatusBadRequest, `{"error": "Unable to parse range"}`, "no sheet found for year", true},
		{"malformed JSON", http.StatusOK, `not json`, "parsing sheets JSON", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, _, err := getDutyForWeek(srv.URL, "sheet-id", "api-key", date("2026-03-25"))
			if err == nil {
				t.Fatal("expected error")
			}
			if tt.wantInErr != "" && !strings.Contains(err.Error(), tt.wantInErr) {
				t.Errorf("expected %q in error, got: %v", tt.wantInErr, err)
			}
			if tt.wantNoSheet && !errors.Is(err, ErrNoSheet) {
				t.Errorf("expected errors.Is(err, ErrNoSheet) to be true, got: %v", err)
			}
			if !tt.wantNoSheet && errors.Is(err, ErrNoSheet) {
				t.Errorf("expected errors.Is(err, ErrNoSheet) to be false, got: %v", err)
			}
		})
	}
}
