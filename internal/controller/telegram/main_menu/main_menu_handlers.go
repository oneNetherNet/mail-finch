package telegram

import (
	keyboards "mail-finch/internal/usecase/telegram/keyboards"
	usecase "mail-finch/internal/usecase/telegram/modules"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Dashboard(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		q.Message.Chat.ID,
		q.Message.MessageID,
		usecase.TextDash(usecase.BuildDashboardData()),
		keyboards.DashboardKeyboard(),
	)

	_, err = bot.Send(edit)
	return err
}

func Contacts(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		q.Message.Chat.ID,
		q.Message.MessageID,
		usecase.ContactsText(),
		keyboards.ContactsKeyboard(),
	)

	_, err = bot.Send(edit)
	return err
}

func Mailings(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	mailingData := usecase.NewMailingData()

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		q.Message.Chat.ID,
		q.Message.MessageID,
		usecase.MailingsText(mailingData),
		keyboards.MailingsKeyboard(mailingData),
	)

	_, err = bot.Send(edit)
	return err
}

func Analytic(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	analyticData := usecase.NewAnalyticData()
	mailings := usecase.NewLastMailings()

	del := tgbotapi.NewDeleteMessage(
		q.Message.Chat.ID,
		q.Message.MessageID,
	)
	bot.Send(del)

	photo := tgbotapi.NewPhoto(
		q.Message.Chat.ID,
		tgbotapi.FilePath("./pkg/images/analytic.jpg"),
	)
	photo.Caption = usecase.AnalyticText(analyticData, mailings)
	photo.ReplyMarkup = keyboards.AnalyticKeyboard(analyticData)

	_, err = bot.Send(photo)
	return err
}

func Help(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery) error {
	_, err := bot.Request(tgbotapi.NewCallback(q.ID, ""))
	if err != nil {
		return err
	}

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		q.Message.Chat.ID,
		q.Message.MessageID,
		usecase.HelpText(),
		keyboards.HelpKeyboard(),
	)

	_, err = bot.Send(edit)
	return err
}
