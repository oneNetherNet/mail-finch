package usecase

import (
	"fmt"
	domain "mail-finch/internal/domain/telegram"
	"mail-finch/internal/usecase/telegram"
	"math/rand/v2"
)

type ButtonData struct {
	domain.Plan
	usecase.MenuAction
}

func NewUser() domain.User {
	plans := map[int]domain.Plan{
		0: domain.Base,
		1: domain.Start,
		2: domain.Pro,
		3: domain.Business,
	}

	planNum := rand.IntN(4)
	userPlanInfo := domain.Plans[plans[planNum]]

	return domain.User{
		CurPlan:  userPlanInfo,
		Contacts: rand.IntN(userPlanInfo.Contacts),
		Mails:    rand.IntN(userPlanInfo.Mails),
	}
}

func SaveUser(id int64) {
	domain.UsersPlans[id] = NewUser()
}

func GetAvailablePlans(cur domain.Plan) []ButtonData {
	plans := map[domain.Plan]usecase.MenuAction{
		domain.Base:     usecase.CPBase,
		domain.Start:    usecase.CPStart,
		domain.Pro:      usecase.CPPro,
		domain.Business: usecase.CPBusiness,
	}

	allPlans := []domain.Plan{domain.Base, domain.Start, domain.Pro, domain.Business}
	avPlans := make([]ButtonData, 0, 3)

	for _, plan := range allPlans {
		if plan != cur {
			avPlans = append(avPlans, ButtonData{plan, plans[plan]})
		}
	}

	return avPlans
}

func ChangePlanText(id int64) string {
	user := domain.UsersPlans[id]
	return fmt.Sprintf(`СМЕНА ТАРИФА

Текущий тариф: %s  
Контакты: %d/%d
Письма: %d/%d в месяц  

Доступные тарифы:
- СТАРТ — 890 ₽/месяц  
  10 000 писем, 2 000 контактов, календарь, шаблоны  
- ПРОФИ — 2 990 ₽/месяц  
  50 000 писем, 10 000 контактов, A/B-тесты, автоматизация  
- БИЗНЕС — от 9 999 ₽/месяц  
  Индивидуальные лимиты, API, выделенный менеджер  

Годовая оплата: −2 месяца в подарок ❄️  

Полную информацию о тарифах вы можете посмотреть на *нашем сайте*`,
		user.CurPlan.Name,
		user.Contacts,
		user.CurPlan.Contacts,
		user.Mails,
		user.CurPlan.Mails)
}
