package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("parent_id").Nullable().References("units").RestrictOnDelete()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}
