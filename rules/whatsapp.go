// Package rules holds validation rules shared by more than one handler.
package rules

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/utils/helpers/phone"
)

// Whatsapp checks the number is plausible and unused, comparing it the way it is stored. Pass the user being updated to let them keep their own.
func Whatsapp(ignore *models.User) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		number := phone.Normalize(field.String())
		if len(number) < 10 || len(number) > 15 {
			return field.Fail("The :attribute must be a valid phone number.")
		}

		query := model.Query[models.User]().Where("whatsapp", "=", number)
		if ignore != nil {
			query = query.Where("id", "!=", ignore.ID)
		}

		taken, err := query.Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return field.Fail("The :attribute has already been taken.")
		}

		return nil
	})
}
