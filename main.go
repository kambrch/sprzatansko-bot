// Package main is the entry point for the sprzatansko Telegram bot.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	telebot "gopkg.in/telebot.v4"
)

// checkAheadWeek fetches duty 14 days ahead of now and calls notify if that week is unassigned.
// Returns ErrNoSheet if the ahead week's year sheet does not exist yet.
func checkAheadWeek(baseURL, sheetsID, apiKey string, now time.Time, notify func(string) error) error {
	ahead := now.AddDate(0, 0, 14)
	people, weekStart, err := getDutyForWeek(baseURL, sheetsID, apiKey, ahead)
	if err != nil {
		return err
	}
	if len(people) == 0 {
		return notify(fmt.Sprintf("Brak dyżurnych na tydzień zaczynający się od %s.\nZgłoś się na ochotnika!", weekStart))
	}
	return nil
}

func main() {
	botToken := os.Getenv("BOT_TOKEN")
	sheetsID := os.Getenv("GOOGLE_SHEETS_ID")
	apiKey := os.Getenv("GOOGLE_API_KEY")
	groupChatIDStr := os.Getenv("GROUP_CHAT_ID")
	socketPath := os.Getenv("SOCKET_PATH")

	if botToken == "" || sheetsID == "" || apiKey == "" || groupChatIDStr == "" {
		log.Fatal("missing required env vars: BOT_TOKEN, GOOGLE_SHEETS_ID, GOOGLE_API_KEY, GROUP_CHAT_ID")
	}

	groupChatID, err := strconv.ParseInt(groupChatIDStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid GROUP_CHAT_ID %q: %v", groupChatIDStr, err) //nolint:gosec // groupChatIDStr is a trusted env var
	}

	if socketPath == "" {
		socketPath = "/run/sprzatansko-bot/bot.sock"
	}

	pref := telebot.Settings{
		Token:  botToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := telebot.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	b.Handle("/hello", func(c telebot.Context) error {
		return c.Send("Hello!")
	})

	b.Handle("/duty", func(c telebot.Context) error {
		people, weekStart, err := getDutyForWeek(sheetsBaseURL, sheetsID, apiKey, time.Now())
		if err != nil {
			log.Printf("/duty error: %v", err)
			return c.Send("Nie udało się sprawdzić grafiku. Spróbuj ponownie później.")
		}
		return c.Send(FormatDutyMessage(people, weekStart))
	})

	remindHandler := func(cmd string) string {
		if cmd != "remind" {
			return "unknown command\n"
		}
		people, weekStart, err := getDutyForWeek(sheetsBaseURL, sheetsID, apiKey, time.Now())
		if err != nil {
			log.Printf("remind error: %v", err)
			return fmt.Sprintf("error: %v\n", err)
		}
		msg := FormatDutyMessage(people, weekStart)
		if len(people) == 0 {
			msg += "\nZgłoś się na ochotnika!"
		}
		_, err = b.Send(&telebot.Chat{ID: groupChatID}, msg)
		if err != nil {
			log.Printf("remind send error: %v", err)
			return fmt.Sprintf("error: %v\n", err)
		}
		err = checkAheadWeek(sheetsBaseURL, sheetsID, apiKey, time.Now(), func(aheadMsg string) error {
			_, sendErr := b.Send(&telebot.Chat{ID: groupChatID}, aheadMsg)
			return sendErr
		})
		switch {
		case errors.Is(err, ErrNoSheet):
			log.Printf("remind: no sheet for ahead week, skipping empty-week check")
		case err != nil:
			log.Printf("remind: ahead-week error: %v", err)
			return fmt.Sprintf("error: %v\n", err)
		}
		return "ok\n"
	}

	ln, done, err := startSocketListener(socketPath, remindHandler)
	if err != nil {
		log.Fatalf("socket listener: %v", err)
	}
	defer func() { _ = os.Remove(socketPath) }() //nolint:gosec // path from env var

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("shutting down...")
		_ = ln.Close()
		<-done
		b.Stop()
	}()

	b.Start()
}
