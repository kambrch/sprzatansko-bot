package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func stubHandler(cmd string) string {
	switch cmd {
	case "remind":
		return "ok\n"
	case "fail":
		return "error: something broke\n"
	default:
		return "unknown command\n"
	}
}

// socketRoundTrip dials the Unix socket, sends cmd, and returns the response.
func socketRoundTrip(t *testing.T, path, cmd string) string {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	_, err = conn.Write([]byte(cmd + "\n"))
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(buf[:n])
}

func TestSocketListener_Remind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")
	ln, done, err := startSocketListener(path, stubHandler)
	if err != nil {
		t.Fatalf("startSocketListener: %v", err)
	}
	defer func() { _ = ln.Close(); <-done }()

	got := socketRoundTrip(t, path, "remind")
	if got != "ok\n" {
		t.Errorf("got %q, want %q", got, "ok\n")
	}
}

func TestSocketListener_Error(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")
	ln, done, err := startSocketListener(path, stubHandler)
	if err != nil {
		t.Fatalf("startSocketListener: %v", err)
	}
	defer func() { _ = ln.Close(); <-done }()

	got := socketRoundTrip(t, path, "fail")
	if got != "error: something broke\n" {
		t.Errorf("got %q, want %q", got, "error: something broke\n")
	}
}

func TestSocketListener_UnknownCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")
	ln, done, err := startSocketListener(path, stubHandler)
	if err != nil {
		t.Fatalf("startSocketListener: %v", err)
	}
	defer func() { _ = ln.Close(); <-done }()

	got := socketRoundTrip(t, path, "foo")
	if got != "unknown command\n" {
		t.Errorf("got %q, want %q", got, "unknown command\n")
	}
}

func TestSocketListener_CleanShutdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")
	ln, done, err := startSocketListener(path, stubHandler)
	if err != nil {
		t.Fatalf("startSocketListener: %v", err)
	}

	_ = ln.Close()

	select {
	case <-done:
		// accept loop exited cleanly
	case <-time.After(2 * time.Second):
		t.Fatal("accept loop did not exit within 2s after listener close")
	}
}

func TestSocketListener_RemovesStaleSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sock")

	// Create a stale file at the socket path.
	if err := os.WriteFile(path, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}

	ln, done, err := startSocketListener(path, stubHandler)
	if err != nil {
		t.Fatalf("startSocketListener should succeed despite stale file: %v", err)
	}
	defer func() { _ = ln.Close(); <-done }()

	got := socketRoundTrip(t, path, "remind")
	if got != "ok\n" {
		t.Errorf("got %q, want %q", got, "ok\n")
	}
}
