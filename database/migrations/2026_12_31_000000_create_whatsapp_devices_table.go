package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// It starts with one default device: logging in needs a code sent over WhatsApp, so without a device nobody could log
// in to add the first. Its QR code is also printed in the log of whatsapp-baileys.
func createWhatsAppDevicesTable(ctx context.Context) error {
	err := schema.Create(ctx, "whatsapp_devices", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("jid").Nullable()
		table.String("status").Default("close")
		table.Boolean("enabled").Default(true)
		table.Boolean("is_default").Default(false)
		table.Text("creds").Nullable()
		table.String("lease_owner").Nullable()
		table.Timestamp("lease_expires_at").Nullable()
		table.BigInteger("write_seq").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "create unique index whatsapp_devices_one_default on whatsapp_devices (is_default) where is_default"); err != nil {
		return err
	}

	_, err = db.Exec(ctx, `insert into whatsapp_devices (id, name, is_default, created_at, updated_at)
		values (gen_random_uuid(), 'Utama', true, now() at time zone 'utc', now() at time zone 'utc')`)

	return err
}
