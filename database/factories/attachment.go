package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Attachment = factory.New(func(_ *factory.Faker) models.Attachment {
	return models.Attachment{
		FilePath: "attachments/fixture.pdf",
		FileName: "fixture.pdf",
		FileSize: 1,
	}
})
