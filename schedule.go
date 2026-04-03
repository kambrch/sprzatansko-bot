package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

// ErrNoSheet is returned when the Google Sheets API has no tab for the requested year.
var ErrNoSheet = errors.New("no sheet for year")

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
	weekStart = monday.Format(dateLayout)
	for _, r := range rows {
		if r.date.Equal(monday) {
			return r.people, weekStart
		}
	}
	return nil, weekStart
}

// FormatDutyMessage formats the duty information for a given week.
// Returns a Polish-language message listing the assigned people,
// or a "no duty assigned" message if people is empty.
func FormatDutyMessage(people []string, weekStart string) string {
	if len(people) == 0 {
		return fmt.Sprintf("Brak dyżurnych na tydzień zaczynający się od %s.", weekStart)
	}
	return fmt.Sprintf("Dyżurni na tydzień zaczynający się od %s:\n%s", weekStart, strings.Join(people, "\n"))
}

type sheetsResponse struct {
	Values [][]string `json:"values"`
}

func parseRows(values [][]string) []scheduleRow {
	var rows []scheduleRow
	for i, row := range values {
		if i == 0 {
			continue // skip header
		}
		if len(row) == 0 {
			continue
		}
		d, err := time.Parse(dateLayout, strings.TrimSpace(row[0]))
		if err != nil {
			log.Printf("schedule: skipping row %d: cannot parse date %q: %v", i+1, row[0], err)
			continue
		}
		var people []string
		for _, col := range row[1:] {
			col = strings.TrimSpace(col)
			if col != "" {
				people = append(people, col)
			}
		}
		rows = append(rows, scheduleRow{date: d, people: people})
	}
	return rows
}

const sheetsBaseURL = "https://sheets.googleapis.com/v4/spreadsheets"

var sheetsClient = &http.Client{Timeout: 10 * time.Second}

func fetchSheet(baseURL, sheetsID, apiKey string, year int) ([][]string, error) {
	sheetName := strconv.Itoa(year)
	url := fmt.Sprintf("%s/%s/values/%s!A:C?key=%s", baseURL, sheetsID, sheetName, apiKey)

	resp, err := sheetsClient.Get(url) //nolint:gosec // URL built from validated env vars, not user input
	if err != nil {
		return nil, fmt.Errorf("sheets request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading sheets response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("no sheet found for year %d (HTTP %d): %w", year, resp.StatusCode, ErrNoSheet)
		}
		return nil, fmt.Errorf("sheets API error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var sr sheetsResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		return nil, fmt.Errorf("parsing sheets JSON: %w", err)
	}
	return sr.Values, nil
}

// GetDutyForWeek fetches the schedule from Google Sheets and returns the
// assigned people for the week containing now.
// On error, people and weekStart are undefined.
func GetDutyForWeek(sheetsID, apiKey string, now time.Time) ([]string, string, error) {
	return getDutyForWeek(sheetsBaseURL, sheetsID, apiKey, now)
}

func getDutyForWeek(baseURL, sheetsID, apiKey string, now time.Time) ([]string, string, error) {
	values, err := fetchSheet(baseURL, sheetsID, apiKey, now.Year())
	if err != nil {
		return nil, "", err
	}
	rows := parseRows(values)
	people, weekStart := findDuty(rows, now)
	return people, weekStart, nil
}
