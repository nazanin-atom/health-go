package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "user_units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("user_id", "unit_id")
		table.Index("unit_id")
	})
}
