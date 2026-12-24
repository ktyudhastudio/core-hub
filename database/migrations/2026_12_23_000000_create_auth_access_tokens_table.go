package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuthAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "auth_access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Nullable()
		table.String("device_id").Nullable().Index()
		table.String("token").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
