package usecase

import (
	"fmt"
	domain "mail-finch/internal/domain/telegram"
)

func BuildStartMessage() domain.StartData {
	return domain.StartData{
		Plan: "base",
	}
}

func StartText(s domain.StartData) string {
	return fmt.Sprintf(
		`👋Добро пожаловать в Mailfinch!

Ваша горячая/холодная Email рассылка в хороших руках!

Вы выбрали тариф %s, у вас в распоряжении много инструментов для знакомства с email-маркетингом.

У нас есть 3 минутное обучение для понимания как пользоваться нашим инструментом, хотите ознакомиться или разберетесь сами?`, s.Plan)
}
