package seeders

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// permissionNames is every permission of the current features, named "<object> <action>".
// Every handler checks one of these; super-admin holds none and passes all.
var permissionNames = []string{
	"users read", "users create", "users update", "users delete", "users assign-roles",
	"roles read", "roles create", "roles update", "roles delete", "roles manage",
	"permissions read", "permissions create", "permissions update", "permissions delete", "permissions manage",
	"api-keys read", "api-keys create", "api-keys update", "api-keys delete",
	"whatsapp read", "whatsapp send", "whatsapp broadcast", "whatsapp status",
	"whatsapp-devices read", "whatsapp-devices manage",
	"whatsapp-chats manage", "whatsapp-groups read", "whatsapp-groups manage", "whatsapp-privacy read", "whatsapp-privacy manage",
	"whatsapp-connection manage", "whatsapp-calls manage",
	"storage-files read", "storage-files upload", "storage-files replace", "storage-files delete",
	"storage-folders read", "storage-folders create", "storage-folders rename", "storage-folders delete",
	"dashboard read",
}

func isReadOnly(name string) bool {
	return strings.HasSuffix(name, " read") || name == "whatsapp status"
}

// rolePermissions maps each role to the permissions it holds; super-admin passes every check without any.
var rolePermissions = map[string]func(string) bool{
	models.SuperAdminRole: func(string) bool { return true },
	"admin": func(name string) bool {
		return !strings.HasPrefix(name, "roles ") && !strings.HasPrefix(name, "permissions ")
	},
	"editor": func(name string) bool {
		return isReadOnly(name) || slices.Contains([]string{"whatsapp send", "whatsapp broadcast", "storage-files upload", "storage-files replace", "storage-folders create"}, name)
	},
	"viewer": isReadOnly,
}

// access is idempotent: it creates what is missing and re-syncs each role's permissions.
func access(ctx context.Context) error {
	ids := map[string]int64{}
	for _, name := range permissionNames {
		permission, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return err
		}
		ids[name] = permission.ID
	}

	for roleName, allowed := range rolePermissions {
		role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": roleName}, nil)
		if err != nil {
			return err
		}

		var granted []int64
		for _, name := range permissionNames {
			if roleName != models.SuperAdminRole && allowed(name) {
				granted = append(granted, ids[name])
			}
		}

		if _, err := model.Sync(ctx, &role, "permissions", granted); err != nil {
			return err
		}
	}

	return nil
}
