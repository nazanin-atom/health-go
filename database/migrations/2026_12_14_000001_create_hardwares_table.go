package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHardwaresTable(ctx context.Context) error {
	return schema.Create(ctx, "hardwares", func(table *schema.Blueprint) {
		table.ID()
		table.String("n_code").Length(10).References("persons", "n_code").RestrictOnDelete()
		table.String("pc_name")
		table.String("type").Nullable()
		table.String("os").Nullable()
		table.String("ip_valid").Nullable()
		table.String("ip_local").Nullable()
		table.String("mac").Nullable()
		table.String("net_type").Nullable()
		table.String("switch").Nullable()
		table.String("port").Nullable()
		table.Boolean("shutdown").Default(true)
		table.String("vlan").Nullable()
		table.String("motherboard").Nullable()
		table.String("cpu").Nullable()
		table.String("ram").Nullable()
		table.String("hdd").Nullable()
		table.Text("comments").Nullable()
		table.Boolean("mark").Default(false)
		table.Date("clean_at").Nullable()
		table.Timestamps()

		table.Index("n_code")
	})
}
