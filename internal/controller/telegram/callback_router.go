package telegram

import (
	analytic "mail-finch/internal/controller/telegram/analytic"
	change_plan "mail-finch/internal/controller/telegram/change_plan"
	contacts "mail-finch/internal/controller/telegram/contacts"
	dashboard "mail-finch/internal/controller/telegram/dashboard"
	help "mail-finch/internal/controller/telegram/help"
	mailings "mail-finch/internal/controller/telegram/mailings"
	main_menu "mail-finch/internal/controller/telegram/main_menu"
	start_menu "mail-finch/internal/controller/telegram/start_menu"
	usecase "mail-finch/internal/usecase/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type CallbackHandler func(*tgbotapi.BotAPI, *tgbotapi.CallbackQuery) error

var CallbackRouter = map[usecase.MenuAction]CallbackHandler{
	usecase.MenuDashboard: main_menu.Dashboard,
	usecase.MenuContacts:  main_menu.Contacts,
	usecase.MenuMailings:  main_menu.Mailings,
	usecase.MenuStatistic: main_menu.Analytic,
	usecase.MenuHelp:      main_menu.Help,

	usecase.DashBack:   dashboard.DashBack,
	usecase.DashActive: dashboard.DashActive,
	usecase.DashAll:    dashboard.DashAll,

	usecase.SMenu:   start_menu.StartMenu,
	usecase.SChPlan: start_menu.ChangePlan,

	usecase.CPBack: change_plan.ChangePlanBack,

	usecase.ContBack: contacts.ContBack,

	usecase.MailBack: mailings.MailBack,

	usecase.AnBack: analytic.AnBack,

	usecase.HelpBack: help.HelpBack,
}
