package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func makeAuthAccessTokensExpiryNullable(ctx context.Context) error {
	return schema.Alter(ctx, "auth_access_tokens", func(table *schema.Blueprint) {
		table.Timestamp("expires_at").Nullable().Change()
	})
}
