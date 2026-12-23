package users

import (
	"context"

	"app/models"
	"app/usecases/crud"
	"app/utils/helpers/phone"
)

type UpdateUser struct {
	Repo crud.Saver[models.User]
}

func (u UpdateUser) Execute(ctx context.Context, user *models.User, name, email, whatsapp string) error {
	if email != user.Email {
		user.EmailVerifiedAt = nil
	}
	number := phone.Normalize(whatsapp)
	user.Name, user.Email, user.Whatsapp = name, email, &number

	return u.Repo.Save(ctx, user)
}
