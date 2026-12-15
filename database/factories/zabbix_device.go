package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ZabbixDevice = factory.New(func(fake *factory.Faker) models.ZabbixDevice {
	outItemID := "100001"
	inItemID := "100002"
	return models.ZabbixDevice{
		Name:            fake.Name(),
		Type:            models.ZabbixDeviceTypeNetwork,
		OutItemID:       &outItemID,
		InItemID:        &inItemID,
		InitialDuration: 3600,
		IsActive:        true,
	}
})
