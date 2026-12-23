package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Role = factory.New(func(fake *factory.Faker) models.Role {
	return models.Role{Name: fake.Unique().Slug()}
})
