// Package main is the entry point for the sprzatansko Telegram bot.
package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

const socketReadTimeout = 10 * time.Second

// startSocketListener opens a Unix domain socket at path and spawns a
// goroutine that accepts connections, reads one line per connection,
// passes it to handler, and writes back the result.
//
// Returns the listener (for graceful shutdown) and a channel that closes
// when the accept loop exits.
func startSocketListener(path string, handler func(cmd string) string) (net.Listener, <-chan struct{}, error) {
	_ = os.Remove(path) //nolint:gosec // path comes from trusted env var / default constant

	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, nil, err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return // listener closed
			}
			handleConn(conn, handler)
		}
	}()

	return ln, done, nil
}

func handleConn(conn net.Conn, handler func(cmd string) string) {
	defer func() { _ = conn.Close() }()

	_ = conn.SetReadDeadline(time.Now().Add(socketReadTimeout))

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	cmd := strings.TrimSpace(scanner.Text())
	if cmd == "" {
		return
	}

	resp := handler(cmd)
	_, err := conn.Write([]byte(resp))
	if err != nil {
		log.Printf("socket: write error: %v", err)
	}
}
