package usecase

import (
	"fmt"
	domain "mail-finch/internal/domain/telegram"
	"math/rand/v2"
)

func NewMailingData() domain.MailingData {
	n := rand.IntN(2)

	return domain.MailingData{
		Active: n,
		Draft:  n,
		Done:   n,
	}
}

func MailingsText(m domain.MailingData) string {
	if m.Active == 0 && m.Draft == 0 && m.Done == 0 {
		return `РАССЫЛКИ

📭 У вас пока нет созданных рассылок.

Начните с первого письма:
Простой текст, HTML или шаблон

📚 КАК ЭТО РАБОТАЕТ  
3 шага: письмо → получатели → отправка`
	}

	return fmt.Sprintf(`РАССЫЛКИ

📊 Активных: %d
📭 Черновиков: %d  
✅ Завершённых: %d`, m.Active, m.Draft, m.Done)
}
