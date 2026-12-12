package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Timestamp("start_at")
		table.Timestamp("end_at").Nullable()
		table.Boolean("is_completed").Default(false)
		table.ForeignID("unit_id").Nullable().References("units").NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
		table.Index("unit_id")
		table.Index("user_id")
	})
}
