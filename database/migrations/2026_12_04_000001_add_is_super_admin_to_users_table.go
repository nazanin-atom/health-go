package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIsSuperAdminToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_super_admin").Default(false)
	})
}
