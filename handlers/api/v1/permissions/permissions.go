package permissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	roleresponse "app/responses/roles"
	"app/usecases"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy}

var manage = models.HasPermission("permissions manage")

const nameFormat = `^[a-z0-9_-]+( [a-z0-9_-]+)+$`

type NewPermission struct {
	Name string `json:"name"`
}

func (f *NewPermission) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100), rule.Regex(nameFormat), model.Unique[models.Permission]()))
}

type PermissionChanges struct {
	Name string `json:"name"`

	permission *models.Permission
}

func (f *PermissionChanges) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100), rule.Regex(nameFormat), model.Unique[models.Permission]().Ignore(f.permission)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	permissions, err := usecases.From(r).Access.Permissions.List.Execute(r, paging.Page(r))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(permissions, roleresponse.NewPermission)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	var form NewPermission
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	permission := models.Permission{Name: form.Name}
	if err := usecases.From(r).Access.Permissions.Create.Execute(r, &permission); err != nil {
		return web.Fail(err)
	}

	return responses.Created(roleresponse.NewPermission(permission))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	permission, err := usecases.From(r).Access.Permissions.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(roleresponse.NewPermission(permission))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	permission, err := usecases.From(r).Access.Permissions.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	form := PermissionChanges{permission: &permission}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	permission.Name = form.Name
	if err := usecases.From(r).Access.Permissions.Update.Execute(r, &permission); err != nil {
		return web.Fail(err)
	}

	return responses.Success(roleresponse.NewPermission(permission))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	permission, err := usecases.From(r).Access.Permissions.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Access.Permissions.Delete.Execute(r, &permission); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}
