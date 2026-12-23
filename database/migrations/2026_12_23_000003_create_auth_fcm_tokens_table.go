package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuthFCMTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "auth_fcm_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("user_agent").Nullable()
		table.Text("fcm_token")
		table.String("device_id")
		table.String("platform").Nullable()
		table.String("app_version").Nullable()
		table.String("status").Default("active")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "device_id")
		table.Index("device_id", "status")
	})
}
