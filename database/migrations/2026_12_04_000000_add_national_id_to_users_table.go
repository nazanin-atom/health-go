package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNationalIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("email").Nullable().Change()
		table.String("national_id").Length(10).Nullable().Unique()
	})
}
