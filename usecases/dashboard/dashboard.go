// Package dashboard holds the numbers the dashboard shows.
package dashboard

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	logrepo "app/repositories/whatsapp/messages"
)

const Days = 14

type Usecases struct {
	Summary Summary
}

func New() Usecases {
	return Usecases{Summary: Summary{Log: logrepo.New()}}
}

type Totals struct {
	Users, Roles, Permissions, APIKeysActive int
}

type Day struct {
	Date         string
	Sent, Failed int
}

type Result struct {
	Totals   Totals
	Messages logrepo.Totals
	PerDay   []Day
	Recent   []models.WhatsAppMessage
}

type Summary struct{ Log logrepo.Repository }

func (u Summary) Execute(ctx context.Context) (Result, error) {
	var res Result
	var err error

	if res.Totals.Users, err = model.Query[models.User]().Count(ctx); err != nil {
		return res, err
	}
	if res.Totals.Roles, err = model.Query[models.Role]().Count(ctx); err != nil {
		return res, err
	}
	if res.Totals.Permissions, err = model.Query[models.Permission]().Count(ctx); err != nil {
		return res, err
	}

	now := date.Now(ctx).UTC()
	res.Totals.APIKeysActive, err = model.Query[models.AccessToken]().
		Where("name", "=", models.APIKey).
		WhereNull("revoked_at").
		WhereGroup(func(q *model.Builder[models.AccessToken]) *model.Builder[models.AccessToken] {
			return q.WhereNull("expires_at").OrWhere("expires_at", ">", now)
		}).
		Count(ctx)
	if err != nil {
		return res, err
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if res.Messages, err = u.Log.Totals(ctx, today); err != nil {
		return res, err
	}

	since := today.AddDate(0, 0, -(Days - 1))
	counts, err := u.Log.PerDay(ctx, since)
	if err != nil {
		return res, err
	}

	res.PerDay = make([]Day, Days)
	index := map[string]int{}
	for i := range res.PerDay {
		day := since.AddDate(0, 0, i).Format("2006-01-02")
		res.PerDay[i].Date, index[day] = day, i
	}
	for _, c := range counts {
		i, ok := index[c.Day]
		switch {
		case !ok:
		case c.Status == models.MessageSent:
			res.PerDay[i].Sent = c.Total
		case c.Status == models.MessageFailed:
			res.PerDay[i].Failed = c.Total
		}
	}

	res.Recent, err = u.Log.Recent(ctx, 8)

	return res, err
}
