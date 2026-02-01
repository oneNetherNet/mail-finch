package usecase

type MenuAction string

const (
	MenuQuickStart MenuAction = "menu:quick_start"
	MenuDashboard  MenuAction = "menu:dashboard"
	MenuContacts   MenuAction = "menu:contacts"
	MenuMailings   MenuAction = "menu:mailings"
	MenuAutomation MenuAction = "menu:automation"
	MenuStatistic  MenuAction = "menu:statistic"
	MenuSettings   MenuAction = "menu:settings"
	MenuHelp       MenuAction = "menu:help"

	DashActive MenuAction = "dash:active"
	DashAll    MenuAction = "dash:all"
	DashBack   MenuAction = "dash:back"
	DasheStop  MenuAction = "dashe:stop"
	DasheEdit  MenuAction = "dashe:edit"

	SStartGuide MenuAction = "s:start-guide"
	SChPlan     MenuAction = "s:ch-plan"
	SMenu       MenuAction = "s:menu"
	SWthGuide   MenuAction = "s:wth-guide"

	CPBase     MenuAction = "cp:base"
	CPStart    MenuAction = "cp:start"
	CPPro      MenuAction = "cp:pro"
	CPBusiness MenuAction = "cp:business"
	CPBack     MenuAction = "cp:back"

	ContImport MenuAction = "cont:import"
	ContHand   MenuAction = "cont:hand"
	ContBack   MenuAction = "cont:back"

	MailNew   MenuAction = "mail:new"
	MailMy    MenuAction = "mail:my"
	MailQueue MenuAction = "mail:queue"
	MailDraft MenuAction = "mail:draft"
	MailStat  MenuAction = "mail:stat"
	MailBack  MenuAction = "mail:back"

	AnChoose MenuAction = "an:choose"
	AnComp   MenuAction = "an:comp"
	AnExport MenuAction = "an:export"
	AnGuide  MenuAction = "an:guide"
	AnBack   MenuAction = "an:back"

	HelpBack  MenuAction = "help:back"
	HelpGuide MenuAction = "help:guide"
)
