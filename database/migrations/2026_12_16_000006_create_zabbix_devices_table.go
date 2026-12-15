package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createZabbixDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "zabbix_devices", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("type").Length(20)
		table.String("out_item_id").Nullable()
		table.String("in_item_id").Nullable()
		table.String("signal_item_id").Nullable()
		table.String("frequency_item_id").Nullable()
		table.String("response_item_id").Nullable()
		table.Integer("initial_duration").Default(3600)
		table.Double("min").Nullable()
		table.Double("max").Nullable()
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("type", "is_active")
		table.Index("sort_order")
	})
}
