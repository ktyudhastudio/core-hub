package access

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	accessrepo "app/repositories/access"
)

type SyncRolePermissions struct{}

// Execute replaces the role's permissions. It reports false when an ID is not a permission.
func (SyncRolePermissions) Execute(ctx context.Context, role *models.Role, permissionIDs []int64) (bool, error) {
	if missing, err := accessrepo.Missing[models.Permission](ctx, permissionIDs); err != nil || missing {
		return false, err
	}

	_, err := model.Sync(ctx, role, "permissions", permissionIDs)

	return err == nil, err
}
