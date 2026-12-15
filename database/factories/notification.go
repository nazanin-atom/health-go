package factories

import (
	"github.com/google/uuid"
	"go.laravel.com/factory"

	"app/models"
)

var Notification = factory.New(func(fake *factory.Faker) models.Notification {
	body := fake.Name()

	return models.Notification{
		ID:    uuid.New(),
		Type:  "test",
		Title: fake.Name(),
		Body:  &body,
		Icon:  "o-bell",
		Color: "text-info",
	}
})

func ReadNotification(fake *factory.Faker, notification *models.Notification) {
	readAt := fake.Now()
	notification.IsRead = true
	notification.ReadAt = &readAt
}
