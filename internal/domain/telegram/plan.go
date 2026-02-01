package domain

type Plan string

type PlanInfo struct {
	Name     Plan
	Contacts int
	Mails    int
}

type User struct {
	CurPlan  PlanInfo
	Contacts int
	Mails    int
}

const (
	Base     Plan = "БАЗОВЫЙ 🆓"
	Start    Plan = "СТАРТ"
	Pro      Plan = "ПРОФИ"
	Business Plan = "БИЗНЕС"
)

var BaseInfo = PlanInfo{
	Name:     Base,
	Contacts: 500,
	Mails:    1000,
}

var StartInfo = PlanInfo{
	Name:     Start,
	Contacts: 2000,
	Mails:    10_000,
}

var ProInfo = PlanInfo{
	Name:     Pro,
	Contacts: 10_000,
	Mails:    50_000,
}

var BusinessInfo = PlanInfo{
	Name:     Business,
	Contacts: 1,
	Mails:    1,
}

var Plans = map[Plan]PlanInfo{
	Base:     BaseInfo,
	Start:    StartInfo,
	Pro:      ProInfo,
	Business: BusinessInfo,
}

var UsersPlans = make(map[int64]User)
