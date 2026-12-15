package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func zabbixDevices(ctx context.Context) error {
	for _, device := range zabbixDeviceSeeds {
		values := db.Values{
			"initial_duration": device.InitialDuration,
			"sort_order":       device.SortOrder,
		}
		for column, itemID := range map[string]*string{
			"out_item_id":       device.OutItemID,
			"in_item_id":        device.InItemID,
			"signal_item_id":    device.SignalItemID,
			"frequency_item_id": device.FrequencyItemID,
			"response_item_id":  device.ResponseItemID,
		} {
			if itemID != nil {
				values[column] = *itemID
			}
		}
		if device.Min != nil {
			values["min"] = *device.Min
		}
		if device.Max != nil {
			values["max"] = *device.Max
		}

		if _, _, err := model.FirstOrCreate[models.ZabbixDevice](ctx,
			db.Values{"type": device.Type, "name": device.Name},
			values,
		); err != nil {
			return fmt.Errorf("seed Zabbix device %q: %w", device.Name, err)
		}
	}

	return nil
}

func zabbixString(value string) *string {
	return &value
}

func zabbixFloat(value float64) *float64 {
	return &value
}

var zabbixDeviceSeeds = []models.ZabbixDevice{
	{Type: models.ZabbixDeviceTypeNetwork, Name: "فیبر اصلی", OutItemID: zabbixString("73638"), InItemID: zabbixString("73494"), InitialDuration: 7200, SortOrder: 0},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "a سویچ", OutItemID: zabbixString("77146"), InItemID: zabbixString("76954"), InitialDuration: 7200, SortOrder: 1},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "b سویچ", OutItemID: zabbixString("77154"), InItemID: zabbixString("76962"), InitialDuration: 7200, SortOrder: 2},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "c سویچ", OutItemID: zabbixString("77150"), InItemID: zabbixString("76958"), InitialDuration: 7200, SortOrder: 3},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "e سویچ", OutItemID: zabbixString("77178"), InItemID: zabbixString("76986"), InitialDuration: 7200, SortOrder: 4},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "f سویچ", OutItemID: zabbixString("73649"), InItemID: zabbixString("73505"), InitialDuration: 7200, SortOrder: 5},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "صائین هیدج عمید", OutItemID: zabbixString("74763"), InItemID: zabbixString("74610"), InitialDuration: 7200, SortOrder: 6},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "هفده شهریور", OutItemID: zabbixString("74794"), InItemID: zabbixString("74641"), InitialDuration: 7200, SortOrder: 7},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "مرکز 5", OutItemID: zabbixString("74798"), InItemID: zabbixString("74645"), InitialDuration: 7200, SortOrder: 8},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "قروه شریف درسجین", OutItemID: zabbixString("74799"), InItemID: zabbixString("74646"), InitialDuration: 7200, SortOrder: 9},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "شناط", OutItemID: zabbixString("74771"), InItemID: zabbixString("74618"), InitialDuration: 7200, SortOrder: 10},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "بهورزی", OutItemID: zabbixString("74797"), InItemID: zabbixString("74644"), InitialDuration: 7200, SortOrder: 11},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "دانشکده", OutItemID: zabbixString("74802"), InItemID: zabbixString("74649"), InitialDuration: 7200, SortOrder: 12},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "خرم دره", OutItemID: zabbixString("74767"), InItemID: zabbixString("74614"), InitialDuration: 7200, SortOrder: 13},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "بیمارستان الغدیر", OutItemID: zabbixString("74770"), InItemID: zabbixString("74617"), InitialDuration: 7200, SortOrder: 14},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "بیمارستان امدادی", OutItemID: zabbixString("73647"), InItemID: zabbixString("73503"), InitialDuration: 7200, SortOrder: 15},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "وایرلس هیدج", OutItemID: zabbixString("71639"), InItemID: zabbixString("71648"), InitialDuration: 7200, SortOrder: 16},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "وایرلس صائین قلعه", OutItemID: zabbixString("71439"), InItemID: zabbixString("71448"), InitialDuration: 7200, SortOrder: 17},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "اشتراک", OutItemID: zabbixString("77153"), InItemID: zabbixString("76961"), InitialDuration: 7200, SortOrder: 18},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "آی تی یک", OutItemID: zabbixString("77186"), InItemID: zabbixString("76994"), InitialDuration: 7200, SortOrder: 19},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "آی تی سه", OutItemID: zabbixString("77171"), InItemID: zabbixString("76979"), InitialDuration: 7200, SortOrder: 20},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "هایپر یک", OutItemID: zabbixString("77169"), InItemID: zabbixString("76977"), InitialDuration: 7200, SortOrder: 21},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "هایپر دو", OutItemID: zabbixString("77184"), InItemID: zabbixString("76992"), InitialDuration: 7200, SortOrder: 22},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "هایپر سه", OutItemID: zabbixString("77164"), InItemID: zabbixString("76972"), InitialDuration: 7200, SortOrder: 23},
	{Type: models.ZabbixDeviceTypeNetwork, Name: "پایش", OutItemID: zabbixString("77155"), InItemID: zabbixString("76963"), InitialDuration: 7200, SortOrder: 24},
	{Type: models.ZabbixDeviceTypeWireless, Name: "اعلایی", SignalItemID: zabbixString("75297"), FrequencyItemID: zabbixString("71725"), ResponseItemID: zabbixString("70996"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 0},
	{Type: models.ZabbixDeviceTypeWireless, Name: "17 شهریور", SignalItemID: zabbixString("75231"), FrequencyItemID: zabbixString("71713"), ResponseItemID: zabbixString("71055"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 1},
	{Type: models.ZabbixDeviceTypeWireless, Name: "شناط", SignalItemID: zabbixString("75470"), FrequencyItemID: zabbixString("69540"), ResponseItemID: zabbixString("69426"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 2},
	{Type: models.ZabbixDeviceTypeWireless, Name: "شریف آباد", SignalItemID: zabbixString("75477"), FrequencyItemID: zabbixString("72019"), ResponseItemID: zabbixString("71831"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 3},
	{Type: models.ZabbixDeviceTypeWireless, Name: "صائین قلعه", SignalItemID: zabbixString("75440"), FrequencyItemID: zabbixString("71719"), ResponseItemID: zabbixString("70937"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 4},
	{Type: models.ZabbixDeviceTypeWireless, Name: "مرکز5", SignalItemID: zabbixString("75418"), FrequencyItemID: zabbixString("71246"), ResponseItemID: zabbixString("70577"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 5},
	{Type: models.ZabbixDeviceTypeWireless, Name: "هیدج", SignalItemID: zabbixString("75425"), FrequencyItemID: zabbixString("71266"), ResponseItemID: zabbixString("70701"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 6},
	{Type: models.ZabbixDeviceTypeWireless, Name: "حسین آباد", SignalItemID: zabbixString("75447"), FrequencyItemID: zabbixString("71707"), ResponseItemID: zabbixString("71173"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 7},
	{Type: models.ZabbixDeviceTypeWireless, Name: "عمید آباد", SignalItemID: zabbixString("75312"), FrequencyItemID: zabbixString("71261"), ResponseItemID: zabbixString("70760"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 8},
	{Type: models.ZabbixDeviceTypeWireless, Name: "ارغوان", SignalItemID: zabbixString("75335"), FrequencyItemID: zabbixString("71735"), ResponseItemID: zabbixString("70819"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 9},
	{Type: models.ZabbixDeviceTypeWireless, Name: "بهورزی", SignalItemID: zabbixString("75342"), FrequencyItemID: zabbixString("71251"), ResponseItemID: zabbixString("70518"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 10},
	{Type: models.ZabbixDeviceTypeWireless, Name: "درسجین", SignalItemID: zabbixString("75357"), FrequencyItemID: zabbixString("72009"), ResponseItemID: zabbixString("71949"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 11},
	{Type: models.ZabbixDeviceTypeWireless, Name: "دکل قروه", SignalItemID: zabbixString("75380"), FrequencyItemID: zabbixString("70165"), ResponseItemID: zabbixString("70098"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 12},
	{Type: models.ZabbixDeviceTypeWireless, Name: "قروه", SignalItemID: zabbixString("75395"), FrequencyItemID: zabbixString("72014"), ResponseItemID: zabbixString("71890"), InitialDuration: 3600, Min: zabbixFloat(-85), Max: zabbixFloat(-45), SortOrder: 13},
}
