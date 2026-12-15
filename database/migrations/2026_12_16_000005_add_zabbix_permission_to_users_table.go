package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addZabbixPermissionToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("can_access_zabbix").Default(false)
	})
}
