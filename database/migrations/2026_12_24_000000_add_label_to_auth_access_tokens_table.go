package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addLabelToAuthAccessTokensTable(ctx context.Context) error {
	err := schema.Alter(ctx, "auth_access_tokens", func(table *schema.Blueprint) {
		table.String("label").Nullable()
	})
	if err != nil {
		return err
	}

	// Earlier logins stored the device name in name; every token that exists now is a user login...
	_, err = db.Table("auth_access_tokens").Update(ctx, db.Values{"name": "userAccessToken"})

	return err
}
