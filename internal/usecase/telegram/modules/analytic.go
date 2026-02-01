package usecase

import (
	"fmt"
	domain "mail-finch/internal/domain/telegram"
	"math/rand/v2"
)

func NewAnalyticData() domain.AnalyticData {
	return domain.AnalyticData{
		AllSent:       rand.IntN(20_000),
		AverageOpens:  rand.IntN(60),
		AverageClicks: float32(rand.IntN(10)) + 0.1,
	}
}

func NewLastMailings() []domain.LastMailingData {
	mailings := make([]domain.LastMailingData, 0, 3)
	for i := range 3 {
		mailing := domain.LastMailingData{
			Name:  fmt.Sprintf("Mailing %d", i),
			Opens: float32(rand.IntN(50)) + 0.2,
		}

		mailings = append(mailings, mailing)
	}

	return mailings
}

func AnalyticText(a domain.AnalyticData, m []domain.LastMailingData) string {
	if a.AllSent == 0 {
		return `АНАЛИТИКА

📭 Вы пока не отправляли рассылок.

Чтобы получить первую статистику:  
1. Добавьте контакты  
2. Создайте и отправьте рассылку  
3. Отслеживайте открытия и клики в реальном времени`
	}

	return fmt.Sprintf(`АНАЛИТИКА

📊 ОБЩАЯ СТАТИСТИКА  
Отправлено за всё время: %d письма  
Средние показатели: %d%% открытий, %f%% кликов

📈 ПОСЛЕДНИЕ РАССЫЛКИ  
1. %s — %f%% открытий  
2. %s — %f%% открытий  
3. %s — %f%% открытий`,
		a.AllSent,
		a.AverageOpens,
		a.AverageClicks,
		m[0].Name, m[0].Opens,
		m[1].Name, m[1].Opens,
		m[2].Name, m[2].Opens,
	)
}
