package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// access creates the super admin role and the permissions that guard the access endpoints.
func access(ctx context.Context) error {
	if _, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": models.SuperAdminRole}, nil); err != nil {
		return err
	}

	for _, name := range []string{"roles manage", "permissions manage", "users assign-roles"} {
		if _, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, nil); err != nil {
			return err
		}
	}

	return nil
}
