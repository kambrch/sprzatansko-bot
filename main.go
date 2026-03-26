// Package main is the entry point for the sprzatansko Telegram bot.
package main

import (
	"log"
	"os"
	"time"

	telebot "gopkg.in/telebot.v4"
)

func main() {
	botToken := os.Getenv("bot_token")
	sheetsID := os.Getenv("google_sheets_id")
	apiKey := os.Getenv("google_api_key")

	if botToken == "" || sheetsID == "" || apiKey == "" {
		log.Fatal("missing required env vars: bot_token, google_sheets_id, google_api_key")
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
		people, weekStart, err := GetDutyForWeek(sheetsID, apiKey, time.Now())
		if err != nil {
			log.Printf("/duty error: %v", err)
			return c.Send("Nie udało się sprawdzić grafiku. Spróbuj ponownie później.")
		}
		return c.Send(FormatDutyMessage(people, weekStart))
	})

	b.Start()
}
