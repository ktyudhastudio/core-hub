package users

import (
	"context"
	"fmt"

	"go.laravel.com/hash"

	"app/models"
	"app/usecases/crud"
)

type CreateUser struct {
	Repo crud.Creator[models.User]
}

func (u CreateUser) Execute(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := models.User{Name: name, Email: email, Password: hashed}
	if err := u.Repo.Create(ctx, &user); err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
