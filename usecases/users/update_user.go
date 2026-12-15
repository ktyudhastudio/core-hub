package users

import (
	"context"
	"fmt"

	"go.laravel.com/hash"

	"app/models"
	"app/usecases/crud"
)

type UpdateUser struct {
	Repo crud.Saver[models.User]
}

// An empty password keeps the current one.
func (u UpdateUser) Execute(ctx context.Context, user *models.User, name, email, password string) error {
	if email != user.Email {
		user.EmailVerifiedAt = nil
	}
	user.Name, user.Email = name, email

	if password != "" {
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		user.Password = hashed
	}

	return u.Repo.Save(ctx, user)
}
