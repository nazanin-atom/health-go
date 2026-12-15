package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHardwareAuditsTable(ctx context.Context) error {
	return schema.Create(ctx, "hardware_audits", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("hardware_id")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("action").Length(50)
		table.JSON("changes").Nullable()
		table.String("source").Length(50).Default("web")
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamps()
		table.Index("hardware_id", "created_at")
		table.Index("hardware_id", "user_id")
	})
}
