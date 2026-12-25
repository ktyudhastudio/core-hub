package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsAppChatsTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_chats", func(table *schema.Blueprint) {
		table.ID()
		table.String("jid").Unique()
		table.String("name").Nullable()
		table.Boolean("is_group").Default(false)
		table.Integer("unread_count").Default(0)
		table.String("last_message_id").Nullable()
		table.Timestamp("last_message_at").Nullable().Index()
		table.Timestamps()
	})
}
