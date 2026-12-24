package users

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
)

// Grants are the role names and distinct permission names a user holds.
type Grants struct {
	Roles        []string
	Permissions  []string
	IsSuperAdmin bool
}

type ShowGrants struct{}

// Execute gives the super admin every permission, since that role passes each check without holding any.
func (ShowGrants) Execute(ctx context.Context, userID int64) (Grants, error) {
	user, err := model.Query[models.User]().With("roles.permissions").Find(ctx, userID)
	if err != nil {
		return Grants{}, err
	}

	grants := Grants{Roles: []string{}, Permissions: []string{}}
	for _, role := range user.Roles {
		grants.Roles = append(grants.Roles, role.Name)
		grants.IsSuperAdmin = grants.IsSuperAdmin || role.Name == models.SuperAdminRole
		for _, permission := range role.Permissions {
			grants.Permissions = append(grants.Permissions, permission.Name)
		}
	}

	if grants.IsSuperAdmin {
		all, err := model.Query[models.Permission]().Get(ctx)
		if err != nil {
			return Grants{}, err
		}
		for _, permission := range all {
			grants.Permissions = append(grants.Permissions, permission.Name)
		}
	}

	slices.Sort(grants.Permissions)
	grants.Permissions = slices.Compact(grants.Permissions)

	return grants, nil
}
