package telegram

import (
	usecase "mail-finch/internal/usecase/telegram"
	keyboards "mail-finch/internal/usecase/telegram/keyboards"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func ChangePlanBack(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	del := tgbotapi.NewDeleteMessage(
		q.Message.Chat.ID,
		q.Message.MessageID,
	)
	bot.Send(del)

	msg := tgbotapi.NewMessage(q.Message.Chat.ID, usecase.MainMenuText())
	msg.ReplyMarkup = keyboards.MainMenuKeyboard()

	_, err = bot.Send(msg)
	return err
}
