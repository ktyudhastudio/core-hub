package migrations

import (
	"context"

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

	return schema.Create(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("to").Index()
		table.String("kind")
		table.Text("body").Nullable()
		table.String("file_name").Nullable()
		table.String("status").Index()
		table.Text("error").Nullable()
		table.String("batch_id").Nullable().Index()
		table.Timestamps()
	})
}
