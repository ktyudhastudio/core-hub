package roles

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	userresponse "app/responses/users"
	"app/usecases"
)

type Changes struct {
	RoleIDs []int64 `json:"role_ids"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.RoleIDs, rule.Required))
}

// Update replaces the roles a user holds.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("users assign-roles")); err != nil {
		return web.Fail(err)
	}

	user, err := usecases.From(r).Users.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	var form Changes
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	synced, err := usecases.From(r).Access.SyncRoles.Execute(r, &user, form.RoleIDs)
	if err != nil {
		return web.Fail(err)
	}
	if !synced {
		return web.Invalid("role_ids", "One or more roles do not exist.")
	}

	user, err = usecases.From(r).Users.Show.Execute(r, []string{"roles"})
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(userresponse.New(user))
}
