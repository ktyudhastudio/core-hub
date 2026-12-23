package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuthOneTimePasswordsTable(ctx context.Context) error {
	return schema.Create(ctx, "auth_one_time_passwords", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.Integer("attempts").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
	})
}
