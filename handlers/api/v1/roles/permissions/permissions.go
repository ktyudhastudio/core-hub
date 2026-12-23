package permissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	roleresponse "app/responses/roles"
	"app/usecases"
)

type Changes struct {
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PermissionIDs, rule.Required))
}

// Update replaces the permissions a role grants.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("roles manage")); err != nil {
		return web.Fail(err)
	}

	role, err := usecases.From(r).Access.Roles.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	var form Changes
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	synced, err := usecases.From(r).Access.SyncPermissions.Execute(r, &role, form.PermissionIDs)
	if err != nil {
		return web.Fail(err)
	}
	if !synced {
		return web.Invalid("permission_ids", "One or more permissions do not exist.")
	}

	role, err = usecases.From(r).Access.Roles.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(roleresponse.New(role))
}
