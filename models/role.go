package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SuperAdminRole may do everything, so it needs no permissions of its own.
const SuperAdminRole = "super-admin"

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many,table=role_has_permissions"`
}

// Permission is named "<object> <action>", for example "users read".
type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HasPermission allows a user whose roles include the permission, or the super admin role.
func HasPermission(name string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		isSuperAdmin, err := model.Query[Role]().WhereEq("name", SuperAdminRole).WhereExists(heldBy(user.ID, "roles.id")).Exists(ctx)
		if err != nil || isSuperAdmin {
			return auth.Allow(isSuperAdmin)
		}

		granted, err := model.Query[Permission]().WhereEq("name", name).
			WhereExists(db.Table("role_has_permissions").
				WhereColumn("role_has_permissions.permission_id", "=", "permissions.id").
				WhereExists(heldBy(user.ID, "role_has_permissions.role_id"))).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(granted)
	}
}

func heldBy(userID int64, roleColumn string) *db.Query {
	return db.Table("user_has_roles").WhereColumn("user_has_roles.role_id", "=", roleColumn).WhereEq("user_has_roles.user_id", userID)
}
