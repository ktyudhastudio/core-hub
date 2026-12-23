package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func users(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Whatsapp = new("628123456789")
	})
	if err != nil {
		return err
	}

	admin, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": models.SuperAdminRole}, nil)
	if err != nil {
		return err
	}

	return model.Attach(ctx, &user, "roles", admin.ID)
}
