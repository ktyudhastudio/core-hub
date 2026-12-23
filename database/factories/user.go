package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Whatsapp(number string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Whatsapp = &number
	}
}

func Named(name string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Name = name
	}
}
