package telegram

import (
	"mail-finch/internal/usecase/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func HandleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		Start(bot, msg.Chat.ID, msg.From.ID)
	case "help":
		Help(bot, msg.Chat.ID)
	}
}

func HandleCallback(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) {
	action := usecase.MenuAction(q.Data)

	if handler, ok := CallbackRouter[action]; ok {
		_ = handler(bot, q)
	}
}
