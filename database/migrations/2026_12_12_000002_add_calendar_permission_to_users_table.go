package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCalendarPermissionToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("can_access_calendar").Default(false)
	})
}
