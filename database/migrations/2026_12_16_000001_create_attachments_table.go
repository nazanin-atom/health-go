package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").Constrained().CascadeOnDelete()
		table.Index("ticket_id")
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("file_path")
		table.String("file_name")
		table.Integer("file_size")
		table.Timestamps()
		table.Index("file_path")
	})
}
