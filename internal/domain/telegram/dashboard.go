package domain

import (
	"time"
)

type DashboardData struct {
	Sent         int
	Opens        int
	Conv         int
	Date         time.Time
	ActiveEvents int
}

type EventData struct {
	Title     string
	Sent      int
	Opens     int
	Clicks    int
	Sells     int
	IsActive  bool
	CreatedAt time.Time
}
