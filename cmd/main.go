package main

import (
	"log"
	"time"

	"Go-Server-Telegram-Utility/internal/commands"
	"Go-Server-Telegram-Utility/internal/config"
	"Go-Server-Telegram-Utility/internal/monitor"

	tele "gopkg.in/telebot.v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	bot, err := tele.NewBot(tele.Settings{
		Token: cfg.BotToken,
		Poller: &tele.LongPoller{
			Timeout: 10 * time.Second,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	h := commands.NewHandler(bot, cfg)
	h.Register()

	if cfg.AlertEnabled {
		go monitor.Start(bot, cfg)
	}

	log.Println("🤖 Bot server utility aktif...")
	bot.Start()
}