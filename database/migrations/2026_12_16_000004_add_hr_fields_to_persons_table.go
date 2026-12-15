package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addHRFieldsToPersonsTable(ctx context.Context) error {
	return schema.Alter(ctx, "persons", func(table *schema.Blueprint) {
		table.Date("birth_date").Nullable()
		table.Date("hire_date").Nullable()
		table.String("status").Length(20).Default("active")
		table.Index("status")
		table.Index("birth_date")
	})
}
