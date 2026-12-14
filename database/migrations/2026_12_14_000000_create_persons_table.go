package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonsTable(ctx context.Context) error {
	return schema.Create(ctx, "persons", func(table *schema.Blueprint) {
		table.ID()
		table.String("n_code").Length(10).Unique()
		table.String("f_name")
		table.String("l_name")
		table.ForeignID("u_id").References("units").RestrictOnDelete()
		table.String("phone").Length(20).Nullable()
		table.Timestamps()

		table.Index("u_id")
	})
}
