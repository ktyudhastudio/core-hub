package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessTables(ctx context.Context) error {
	for _, master := range []string{"roles", "permissions"} {
		err := schema.Create(ctx, master, func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.Timestamps()
		})
		if err != nil {
			return err
		}
	}

	err := schema.Create(ctx, "role_has_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Unique("role_id", "permission_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_has_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Unique("user_id", "role_id")
	})
	if err != nil {
		return err
	}

	return createWhatsAppTables(ctx)
}

// createWhatsAppTables holds the chat history fed by the whatsapp-baileys webhook. It is built to become a
// data warehouse: no foreign keys, and every unique index of a big table contains its time column, so the
// tables can be turned into TimescaleDB hypertables after a migrate:fresh, for example:
//
//	select create_hypertable('whatsapp_messages', 'message_at', migrate_data => true);
//	select create_hypertable('whatsapp_message_events', 'occurred_at', migrate_data => true);
//
// Timestamps are written in UTC.
func createWhatsAppTables(ctx context.Context) error {
	err := schema.Create(ctx, "whatsapp_chats", func(table *schema.Blueprint) {
		table.ID()
		table.String("jid").Unique()
		table.String("name").Nullable()
		table.Boolean("is_group").Default(false)
		table.Integer("unread_count").Default(0)
		table.String("last_message_id").Nullable()
		table.Timestamp("last_message_at").Nullable().Index()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.String("message_id")
		table.String("jid")
		table.Timestamp("message_at")
		table.Boolean("from_me").Default(false)
		table.String("sender_jid").Nullable()
		table.String("push_name").Nullable()
		table.String("type").Default("text")
		table.Text("text").Nullable()
		table.Text("caption").Nullable()
		table.String("file_name").Nullable()
		table.String("mimetype").Nullable()
		table.String("status").Nullable()
		table.String("quoted_id").Nullable()
		table.Timestamp("received_at").Default(db.Raw("(now() at time zone 'utc')"))

		table.Unique("jid", "message_id", "message_at")
		table.Index("message_at").Algorithm("brin")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "create index whatsapp_messages_jid_message_at_index on whatsapp_messages (jid, message_at desc)"); err != nil {
		return err
	}

	// Analytics stream of message and status events. It never holds message text.
	return schema.Create(ctx, "whatsapp_message_events", func(table *schema.Blueprint) {
		table.UUID("event_id")
		table.String("event")
		table.String("jid")
		table.String("message_id")
		table.Boolean("from_me").Nullable()
		table.String("status").Nullable()
		table.Timestamp("occurred_at")

		table.Unique("event_id", "occurred_at")
		table.Index("occurred_at")
	})
}
