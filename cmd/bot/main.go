package main

import (
	"log"
	"mail-finch/config"
	"mail-finch/internal/controller/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	config, err := config.InitConfig()
	if err != nil {
		log.Fatalf("Failed to load .env")
	}
	bot, err := tgbotapi.NewBotAPI(string(config.TG_API))
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {

		if update.Message != nil {
			telegram.HandleMessage(bot, update.Message)
			continue
		}

		if update.CallbackQuery != nil {
			telegram.HandleCallback(bot, update.CallbackQuery)
			continue
		}
	}
}
