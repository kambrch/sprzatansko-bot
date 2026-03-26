// Package main is the entry point for the sprzatansko Telegram bot.
package main

import (
	"log"
	"os"
	"time"

	telebot "gopkg.in/telebot.v4"
)

func main() {
	pref := telebot.Settings{
		Token:  os.Getenv("bot_token"),
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := telebot.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	b.Handle("/hello", func(c telebot.Context) error {
		return c.Send("Hello!")
	})

	b.Start()
}
