package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTicketComments(ctx context.Context) error {
	if err := schema.Create(ctx, "ticket_comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("ticket_comments").CascadeOnDelete()
		table.Text("body")
		table.Boolean("is_system").Default(false)
		table.String("system_event").Nullable()
		table.Timestamp("deleted_at").Nullable()
		table.Timestamps()
		table.Index("ticket_id", "parent_id", "created_at")
		table.Index("user_id", "created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "ticket_comment_reactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("comment_id").References("ticket_comments").CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("reaction").Length(20)
		table.Timestamps()
		table.Unique("comment_id", "user_id", "reaction")
		table.Index("comment_id", "reaction")
	})
}
