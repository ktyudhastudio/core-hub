package access

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	accessrepo "app/repositories/access"
)

type SyncUserRoles struct{}

// Execute replaces the user's roles. It reports false when an ID is not a role.
func (SyncUserRoles) Execute(ctx context.Context, user *models.User, roleIDs []int64) (bool, error) {
	if missing, err := accessrepo.Missing[models.Role](ctx, roleIDs); err != nil || missing {
		return false, err
	}

	_, err := model.Sync(ctx, user, "roles", roleIDs)

	return err == nil, err
}
