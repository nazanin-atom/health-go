package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("title")
		table.Text("body").Nullable()
		table.String("icon").Default("o-bell")
		table.String("color").Default("text-info")
		table.String("url").Nullable()
		table.JSON("data").Nullable()
		table.Boolean("is_read").Default(false)
		table.Timestamp("read_at").Nullable()
		table.String("dedupe_key").Length(191).Nullable()
		table.Timestamps()

		table.Index("user_id")
		table.Index("is_read")
		table.Index("user_id", "is_read", "created_at")
		table.Unique("user_id", "dedupe_key")
	})
}
