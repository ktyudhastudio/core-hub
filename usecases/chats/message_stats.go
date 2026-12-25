package chats

import (
	"context"
	"time"

	"go.laravel.com/date"

	repo "app/repositories/chats"
)

const statsDays = 14

type MessageStats struct{ Messages repo.Messages }

type Day struct {
	Date                       string
	Incoming, Outgoing, Failed int
}

type Stats struct {
	repo.Totals
	PerDay []Day
}

// Execute counts messages by UTC day: the totals, and the last 14 days including today, zero-filled.
func (u MessageStats) Execute(ctx context.Context) (Stats, error) {
	now := date.Now(ctx).UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	since := today.AddDate(0, 0, -(statsDays - 1))

	totals, err := u.Messages.Totals(ctx, today)
	if err != nil {
		return Stats{}, err
	}

	counted, err := u.Messages.PerDay(ctx, since)
	if err != nil {
		return Stats{}, err
	}
	byDay := make(map[string]repo.DayCount, len(counted))
	for _, c := range counted {
		byDay[c.Day] = c
	}

	stats := Stats{Totals: totals, PerDay: make([]Day, statsDays)}
	for i := range stats.PerDay {
		day := since.AddDate(0, 0, i).Format(time.DateOnly)
		c := byDay[day]
		stats.PerDay[i] = Day{Date: day, Incoming: c.Incoming, Outgoing: c.Outgoing, Failed: c.Failed}
	}

	return stats, nil
}
