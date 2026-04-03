// Package main tests for remind handler helpers.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func sheetsServer(t *testing.T, statusCode int, values [][]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			return
		}
		_ = json.NewEncoder(w).Encode(sheetsResponse{Values: values})
	}))
}

func TestCheckAheadWeek_Assigned(t *testing.T) {
	srv := sheetsServer(t, http.StatusOK, [][]string{
		{"Header", "Osoba 1"},
		{"2026-04-20", "Alice"},
	})
	defer srv.Close()

	var notified bool
	err := checkAheadWeek(srv.URL, "sid", "key", date("2026-04-06"), func(_ string) error {
		notified = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if notified {
		t.Error("notify should not be called when ahead week is assigned")
	}
}

func TestCheckAheadWeek_Empty(t *testing.T) {
	// 2026-04-20 is the Monday 14 days from 2026-04-06
	srv := sheetsServer(t, http.StatusOK, [][]string{
		{"Header", "Osoba 1"},
		{"2026-04-20", ""},
	})
	defer srv.Close()

	var gotMsg string
	err := checkAheadWeek(srv.URL, "sid", "key", date("2026-04-06"), func(msg string) error {
		gotMsg = msg
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "Brak dyżurnych na tydzień zaczynający się od 2026-04-20.\nZgłoś się na ochotnika!"
	if gotMsg != want {
		t.Errorf("notify message = %q, want %q", gotMsg, want)
	}
}

func TestCheckAheadWeek_NoSheet(t *testing.T) {
	srv := sheetsServer(t, http.StatusNotFound, nil)
	defer srv.Close()

	err := checkAheadWeek(srv.URL, "sid", "key", date("2026-04-06"), func(_ string) error {
		t.Error("notify should not be called when sheet is missing")
		return nil
	})
	if !errors.Is(err, ErrNoSheet) {
		t.Errorf("expected ErrNoSheet, got: %v", err)
	}
}
