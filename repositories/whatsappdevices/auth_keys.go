package whatsappdevices

import (
	"context"
	"slices"
	"uuid"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

const authKeysTable = "whatsapp_auth_keys"

// writeChunk keeps one statement below PostgreSQL's limit on bound parameters.
const writeChunk = 1000

// AuthKey is one signal key of a device. Value is the provider's own encoding, stored encrypted.
type AuthKey struct {
	Type  string
	ID    string
	Value string
}

type AuthKeys struct{}

func NewAuthKeys() AuthKeys {
	return AuthKeys{}
}

type authKeyRow struct {
	KeyID string
	Value crypt.Encrypted[string]
}

// Read returns the values found by key id; an id that has no key is left out.
func (AuthKeys) Read(ctx context.Context, device uuid.UUID, kind string, ids []string) (map[string]string, error) {
	values := make(map[string]string, len(ids))

	for chunk := range slices.Chunk(ids, writeChunk) {
		rows, err := db.Table(authKeysTable).Select("key_id", "value").
			Where("device_id", "=", device).Where("type", "=", kind).WhereIn("key_id", chunk).
			Get[authKeyRow](ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			values[row.KeyID] = row.Value.Value
		}
	}

	return values, nil
}

func (AuthKeys) Upsert(ctx context.Context, device uuid.UUID, keys []AuthKey) error {
	for chunk := range slices.Chunk(keys, writeChunk) {
		rows := make([]db.Values, len(chunk))
		for i, key := range chunk {
			rows[i] = db.Values{"device_id": device, "type": key.Type, "key_id": key.ID, "value": crypt.NewEncrypted(key.Value)}
		}

		if _, err := db.Table(authKeysTable).Upsert(ctx, rows, []string{"device_id", "type", "key_id"}, []string{"value"}); err != nil {
			return err
		}
	}

	return nil
}

func (AuthKeys) Delete(ctx context.Context, device uuid.UUID, kind string, ids []string) error {
	for chunk := range slices.Chunk(ids, writeChunk) {
		_, err := db.Table(authKeysTable).Where("device_id", "=", device).Where("type", "=", kind).WhereIn("key_id", chunk).Delete(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

func (AuthKeys) Clear(ctx context.Context, device uuid.UUID) error {
	_, err := db.Table(authKeysTable).Where("device_id", "=", device).Delete(ctx)

	return err
}
