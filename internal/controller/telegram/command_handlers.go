package telegram

import (
	domain "mail-finch/internal/domain/telegram"
	usecase "mail-finch/internal/usecase/telegram"
	keyboards "mail-finch/internal/usecase/telegram/keyboards"
	modules "mail-finch/internal/usecase/telegram/modules"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(bot *tgbotapi.BotAPI, chatID int64, userID int64) {
	if !domain.Users[userID] {
		domain.Users[userID] = true
		modules.SaveUser(userID)
		data := modules.BuildStartMessage()

		msg := tgbotapi.NewMessage(chatID, modules.StartText(data))
		msg.ReplyMarkup = keyboards.StartKeyboard()

		bot.Send(msg)
	} else {
		msg := tgbotapi.NewMessage(chatID, usecase.MainMenuText())
		msg.ReplyMarkup = keyboards.MainMenuKeyboard()

		bot.Send(msg)
	}
}

func Help(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, modules.HelpText())
	msg.ReplyMarkup = keyboards.HelpKeyboard()

	bot.Send(msg)
}
