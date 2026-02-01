package usecase

import (
	domain "mail-finch/internal/domain/telegram"
	"mail-finch/internal/usecase/telegram"
	modules "mail-finch/internal/usecase/telegram/modules"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func btn(text string, action usecase.MenuAction) tgbotapi.InlineKeyboardButton {
	return tgbotapi.NewInlineKeyboardButtonData(text, string(action))
}

func HelpKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("🎓 Пройти обучение в боте", usecase.HelpGuide),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("⬅️ Back", usecase.HelpBack),
		),
	)
}

func MailingsKeyboard(m domain.MailingData) tgbotapi.InlineKeyboardMarkup {
	if m.Active == 0 && m.Done == 0 && m.Draft == 0 {
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				btn("СОЗДАТЬ ПЕРВУЮ РАССЫЛКУ", usecase.MailNew),
			),
			tgbotapi.NewInlineKeyboardRow(
				btn("⬅️ Back", usecase.MailBack),
			),
		)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("НОВАЯ РАССЫЛКА", usecase.MailNew),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("МОИ РАССЫЛКИ", usecase.MailMy),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("ОЧЕРЕДЬ", usecase.MailQueue),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("ЧЕРНОВИКИ", usecase.MailDraft),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("СТАТИСТИКА", usecase.MailStat),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("⬅️ Back", usecase.MailBack),
		),
	)
}

func AnalyticKeyboard(a domain.AnalyticData) tgbotapi.InlineKeyboardMarkup {
	if a.AllSent == 0 {
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				btn("📝 СОЗДАТЬ ПЕРВУЮ РАССЫЛКУ", usecase.MailNew),
			),
			tgbotapi.NewInlineKeyboardRow(
				btn("👥 ДОБАВИТЬ КОНТАКТЫ", usecase.MenuContacts),
			),
			tgbotapi.NewInlineKeyboardRow(
				btn("📚 КАК РАБОТАЕТ АНАЛИТИКА", usecase.AnGuide),
			),
			tgbotapi.NewInlineKeyboardRow(
				btn("⬅️ Back", usecase.AnBack),
			),
		)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("📋 ВЫБРАТЬ РАССЫЛКУ", usecase.AnChoose),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("📊 СРАВНИТЬ ВСЕ", usecase.AnComp),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("📤 ЭКСПОРТ ДАННЫХ", usecase.AnExport),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("⬅️ Back", usecase.AnBack),
		),
	)
}

func ContactsKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("Импорт файла", usecase.ContImport),
			btn("Добавить вручную", usecase.ContHand),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("⬅️ Back", usecase.ContBack),
		),
	)
}

func StartKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("Начать обучение", usecase.SStartGuide),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("Сменить тариф", usecase.SChPlan),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("Меню", usecase.SMenu),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("Использовать без обучения", usecase.SWthGuide),
		),
	)
}

func MainMenuKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("📊 Dashboard", usecase.MenuDashboard),
			btn("👥 Contacts", usecase.MenuContacts),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("✉️ Mailings", usecase.MenuMailings),
			btn("🤖 Automation", usecase.MenuAutomation),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("📈 Analytics", usecase.MenuStatistic),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("🔧 Settings", usecase.MenuSettings),
			btn("💡 Help", usecase.MenuHelp),
		),
	)
}

func ChangePlanKeyboard(id int64) tgbotapi.InlineKeyboardMarkup {
	user := domain.UsersPlans[id]
	buttonsData := modules.GetAvailablePlans(user.CurPlan.Name)

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn(string(buttonsData[0].Plan), buttonsData[0].MenuAction),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn(string(buttonsData[1].Plan), buttonsData[1].MenuAction),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn(string(buttonsData[2].Plan), buttonsData[2].MenuAction),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("Остаться на текущем", usecase.CPBack),
		),
	)
}

func DashboardKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("Активные кампании", usecase.DashActive),
			btn("Все кампании", usecase.DashAll),
		),
		tgbotapi.NewInlineKeyboardRow(
			btn("⬅️ Back", usecase.DashBack),
		),
	)
}

func DashboardEventKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			btn("Пауза", usecase.DasheStop),
			btn("Изменить", usecase.DasheEdit),
		),
	)
}
