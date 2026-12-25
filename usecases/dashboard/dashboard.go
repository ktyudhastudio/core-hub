// Package dashboard holds the numbers the dashboard shows.
package dashboard

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type Usecases struct {
	Summary Summary
}

func New() Usecases {
	return Usecases{Summary: Summary{}}
}

type Totals struct {
	Users, Roles, Permissions, APIKeysActive int
}

type Summary struct{}

func (Summary) Execute(ctx context.Context) (Totals, error) {
	var totals Totals
	var err error

	if totals.Users, err = model.Query[models.User]().Count(ctx); err != nil {
		return totals, err
	}
	if totals.Roles, err = model.Query[models.Role]().Count(ctx); err != nil {
		return totals, err
	}
	if totals.Permissions, err = model.Query[models.Permission]().Count(ctx); err != nil {
		return totals, err
	}

	totals.APIKeysActive, err = model.Query[models.AccessToken]().
		Where("name", "=", models.APIKey).
		WhereNull("revoked_at").
		WhereGroup(func(q *model.Builder[models.AccessToken]) *model.Builder[models.AccessToken] {
			return q.WhereNull("expires_at").OrWhere("expires_at", ">", date.Now(ctx).UTC())
		}).
		Count(ctx)

	return totals, err
}
