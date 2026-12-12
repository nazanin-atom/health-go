package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAbilitiesToAPITokensTable(ctx context.Context) error {
	return schema.Alter(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.JSON("abilities").Default("[]")
	})
}
