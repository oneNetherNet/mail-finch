package telegram

import (
	domain "mail-finch/internal/domain/telegram"
	usecase "mail-finch/internal/usecase/telegram"
	keyboards "mail-finch/internal/usecase/telegram/keyboards"
	modules "mail-finch/internal/usecase/telegram/modules"
	"math/rand/v2"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func DashBack(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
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

func dashAllHelper() []domain.EventData {
	events := make([]domain.EventData, rand.IntN(13))

	for i := range events {
		events[i] = modules.BuildEventData()
	}

	return events
}

func DashAll(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	events := dashAllHelper()

	for _, event := range events {
		msg := tgbotapi.NewMessage(q.Message.Chat.ID, modules.TextEvent(event))
		msg.ReplyMarkup = keyboards.DashboardEventKeyboard()

		_, err := bot.Send(msg)
		if err != nil {
			return err
		}
	}

	if len(events) == 0 {
		msg := tgbotapi.NewMessage(q.Message.Chat.ID, "There are no events here.")
		_, err = bot.Send(msg)
		return err
	}

	return nil
}

func DashActive(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	events := dashAllHelper()

	for _, event := range events {
		if event.IsActive {
			msg := tgbotapi.NewMessage(q.Message.Chat.ID, modules.TextEvent(event))
			msg.ReplyMarkup = keyboards.DashboardEventKeyboard()

			_, err := bot.Send(msg)
			if err != nil {
				return err
			}
		}
	}

	if len(events) == 0 {
		msg := tgbotapi.NewMessage(q.Message.Chat.ID, "There are no active events here.")
		_, err = bot.Send(msg)
		return err
	}

	return nil
}
