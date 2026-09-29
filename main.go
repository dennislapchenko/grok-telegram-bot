package main

import (
	"log"

	"github.com/denisolnce/grok-telegram-bot/bot"
	"github.com/denisolnce/grok-telegram-bot/config"
	"github.com/denisolnce/grok-telegram-bot/history"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	hist := history.NewChatHistory()

	b, err := bot.NewBot(&cfg, hist)
	if err != nil {
		log.Fatal(err)
	}

	b.Run()
}
