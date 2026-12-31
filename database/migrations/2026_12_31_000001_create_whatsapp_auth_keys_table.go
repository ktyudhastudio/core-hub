package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsAppAuthKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_auth_keys", func(table *schema.Blueprint) {
		table.ForeignUUID("device_id").References("whatsapp_devices", "id").CascadeOnDelete()
		table.String("type")
		table.String("key_id")
		table.Text("value")

		table.Primary("device_id", "type", "key_id")
	})
}
