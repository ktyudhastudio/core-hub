package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// whatsapp_message_events is an append-only analytics stream of message and status events. It never holds
// message text. Like whatsapp_messages it can become a hypertable on occurred_at:
//
//	select create_hypertable('whatsapp_message_events', 'occurred_at', migrate_data => true);
func createWhatsAppMessageEventsTable(ctx context.Context) error {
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
