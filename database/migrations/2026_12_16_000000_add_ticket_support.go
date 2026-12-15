package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTicketSupport(ctx context.Context) error {
	if err := schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.Boolean("can_receive_tickets").Default(false)
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
		table.ID()
		table.String("ticket_code").Length(20).Unique()
		table.String("subject").Length(255)
		table.Text("content")
		table.String("priority").Length(20)
		table.String("status").Length(20).Default("created")
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("current_assignee_id").Nullable().References("users").NullOnDelete()
		table.Date("deadline").Nullable()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()
		table.Index("unit_id")
		table.Index("user_id")
		table.Index("current_assignee_id")
		table.Index("status")
		table.Index("created_at")
	})
}
