package tokens

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	tokenrepo "app/repositories/auth/tokens"
)

type Refresh struct {
	Repo  tokenrepo.Repository
	Issue Issue
}

// Execute rotates the pair: the old login is revoked, and the new one keeps its device.
func (u Refresh) Execute(ctx context.Context, refreshToken string) (Pair, error) {
	now := date.Now(ctx)

	refresh, err := u.Repo.FindActiveRefresh(ctx, Hash(refreshToken), now)
	if err != nil {
		return Pair{}, err
	}

	access, err := u.Repo.FindAccess(ctx, refresh.AccessTokenID)
	if err != nil {
		return Pair{}, err
	}

	user, err := model.Query[models.User]().Find(ctx, access.UserID)
	if err != nil {
		return Pair{}, err
	}

	if err := u.Repo.Revoke(ctx, access.ID, now); err != nil {
		return Pair{}, fmt.Errorf("revoke old login: %w", err)
	}

	return u.Issue.Execute(ctx, user, access)
}
