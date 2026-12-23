package users

import (
	"context"
	"fmt"

	"app/models"
	"app/usecases/crud"
	"app/utils/helpers/phone"
)

type CreateUser struct {
	Repo crud.Creator[models.User]
}

func (u CreateUser) Execute(ctx context.Context, name, email, whatsapp string) (models.User, error) {
	number := phone.Normalize(whatsapp)

	user := models.User{Name: name, Email: email, Whatsapp: &number}
	if err := u.Repo.Create(ctx, &user); err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
