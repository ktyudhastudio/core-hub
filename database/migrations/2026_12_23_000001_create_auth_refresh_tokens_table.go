package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuthRefreshTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "auth_refresh_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("access_token_id").References("auth_access_tokens").CascadeOnDelete()
		table.String("token").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
}
