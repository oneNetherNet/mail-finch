package telegram

import (
	usecase "mail-finch/internal/usecase/telegram"
	keyboards "mail-finch/internal/usecase/telegram/keyboards"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func MailBack(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		q.Message.Chat.ID,
		q.Message.MessageID,
		usecase.MainMenuText(),
		keyboards.MainMenuKeyboard(),
	)

	_, err = bot.Send(edit)
	return err
}
