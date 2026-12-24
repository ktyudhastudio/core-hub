package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var demoUsers = []struct{ name, email, whatsapp, role string }{
	{"Yudha", "core@ktyudha.com", "6285848250548", models.SuperAdminRole},
	{"Admin Demo", "admin@core.test", "6281200000001", "admin"},
	{"Editor Demo", "editor@core.test", "6281200000002", "editor"},
	{"Viewer Demo", "viewer@core.test", "6281200000003", "viewer"},
}

// users is idempotent: a demo user is found by email, so running twice adds nobody.
func users(ctx context.Context) error {
	for _, demo := range demoUsers {
		user, _, err := model.FirstOrCreate[models.User](ctx,
			db.Values{"email": demo.email},
			db.Values{"name": demo.name, "whatsapp": demo.whatsapp, "email_verified_at": date.Now(ctx)})
		if err != nil {
			return err
		}

		role, err := model.Query[models.Role]().Where("name", "=", demo.role).First(ctx)
		if err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &user, "roles", []int64{role.ID}); err != nil {
			return err
		}
	}

	return nil
}
