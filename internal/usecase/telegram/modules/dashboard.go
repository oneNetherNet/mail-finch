package usecase

import (
	"fmt"
	"mail-finch/internal/domain/telegram"
	"mail-finch/pkg/helper"
	"math/rand"
	"time"
)

func BuildDashboardData() domain.DashboardData {
	return domain.DashboardData{
		Sent:         rand.Intn(10000),
		Opens:        rand.Intn(7000),
		Conv:         rand.Intn(50),
		Date:         time.Now(),
		ActiveEvents: 13,
	}
}

func BuildEventData() domain.EventData {
	return domain.EventData{
		Title:     "Some event",
		Sent:      rand.Intn(10000),
		Opens:     rand.Intn(7000),
		Clicks:    rand.Intn(500),
		Sells:     rand.Intn(50),
		IsActive:  true,
		CreatedAt: time.Date(2026, time.January, 20, 14, 0, 0, 0, time.UTC),
	}
}

func TextDash(d domain.DashboardData) string {
	openspercent := helper.Percent(d.Opens, d.Sent)
	activeEvents := 3
	return fmt.Sprintf(`📧 Отправлено: %d / 10 000 писем
👁️ Открытия: %d%% (среднее по индустрии: 38%%)
🤑 Конверсия: %d
⏰ Следующая рассылка: %s

Активных кампаний: %d
`, d.Sent, openspercent, d.Conv, d.Date.Format("Monday, January 2, 03:04"), activeEvents)
}

func TextEvent(e domain.EventData) string {
	opensp := helper.Percent(e.Sent, e.Opens)
	sellsp := helper.Percent(e.Sent, e.Sells)
	dur := time.Since(e.CreatedAt)

	return fmt.Sprintf(`🔥 "%s" (идёт %s)
├─ Отправлено: %d
├─ Открыто: %d (%d%%)
├─ Клики: %d
└─ Продажи: %d (%d%%)`, e.Title, helper.FmtDuration(dur), e.Sent, e.Opens, opensp, e.Clicks, e.Sells, sellsp)
}
