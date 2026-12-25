package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// whatsapp_messages is built to become a data warehouse table: no foreign keys, and every unique index
// contains the time column, so after a migrate:fresh it can become a TimescaleDB hypertable, for example:
//
//	select create_hypertable('whatsapp_messages', 'message_at', migrate_data => true);
//
// Timestamps are written in UTC.
func createWhatsAppMessagesTable(ctx context.Context) error {
	err := schema.Create(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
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

	_, err = db.Exec(ctx, "create index whatsapp_messages_jid_message_at_index on whatsapp_messages (jid, message_at desc)")

	return err
}
