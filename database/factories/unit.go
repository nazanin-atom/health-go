package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Unit = factory.New(func(fake *factory.Faker) models.Unit {
	return models.Unit{Name: fake.Name()}
})
