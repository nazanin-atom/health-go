package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Person = factory.New(func(fake *factory.Faker) models.Person {
	return models.Person{
		NCode: fmt.Sprintf("%010d", fake.Unique().Number(0, 999999999)),
		FName: fake.FirstName(),
		LName: fake.LastName(),
		UID:   1,
	}
})

func PersonInUnit(unitID int64) func(*factory.Faker, *models.Person) {
	return func(_ *factory.Faker, person *models.Person) {
		person.UID = unitID
	}
}
