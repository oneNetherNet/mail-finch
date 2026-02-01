package telegram

import (
	usecase "mail-finch/internal/usecase/telegram"
	keyboards "mail-finch/internal/usecase/telegram/keyboards"
	modules "mail-finch/internal/usecase/telegram/modules"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func StartMenu(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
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

func ChangePlan(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	del := tgbotapi.NewDeleteMessage(
		q.Message.Chat.ID,
		q.Message.MessageID,
	)
	bot.Send(del)

	photo := tgbotapi.NewPhoto(
		q.Message.Chat.ID,
		tgbotapi.FilePath("./pkg/images/plans.jpg"),
	)
	photo.Caption = modules.ChangePlanText(q.From.ID)
	photo.ReplyMarkup = keyboards.ChangePlanKeyboard(q.From.ID)

	_, err = bot.Send(photo)
	return err
}
