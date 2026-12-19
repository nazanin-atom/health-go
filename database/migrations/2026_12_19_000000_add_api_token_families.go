package migrations

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addAPITokenFamilies(ctx context.Context) error {
	if err := schema.Alter(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.UUID("family_id").Nullable()
		table.Timestamp("rotated_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Index("family_id")
	}); err != nil {
		return err
	}

	ids, err := db.Table("api_tokens").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		familyID, err := uuid.NewRandom()
		if err != nil {
			return err
		}
		changed, err := db.Table("api_tokens").WhereEq("id", id).Update(ctx, db.Values{"family_id": familyID.String()})
		if err != nil {
			return err
		}
		if changed != 1 {
			return fmt.Errorf("backfill API token family for row %d: updated %d rows", id, changed)
		}
	}

	return schema.Alter(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.UUID("family_id").Change()
	})
}
