package roles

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

var manage = models.HasPermission("roles manage")

type NewRole struct {
	Name string `json:"name"`
}

func (f *NewRole) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100), rule.Regex(`^[a-z0-9_-]+$`), model.Unique[models.Role]()))
}

type RoleChanges struct {
	Name string `json:"name"`

	role *models.Role
}

func (f *RoleChanges) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100), rule.Regex(`^[a-z0-9_-]+$`), model.Unique[models.Role]().Ignore(f.role)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	roles, err := usecases.From(r).Access.Roles.List.Execute(r, paging.Page(r))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(roles, roleresponse.New)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	var form NewRole
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name}
	if err := usecases.From(r).Access.Roles.Create.Execute(r, &role); err != nil {
		return web.Fail(err)
	}

	return responses.Created(roleresponse.New(role))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	role, err := usecases.From(r).Access.Roles.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(roleresponse.New(role))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	role, err := usecases.From(r).Access.Roles.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	form := RoleChanges{role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role.Name = form.Name
	if err := usecases.From(r).Access.Roles.Update.Execute(r, &role); err != nil {
		return web.Fail(err)
	}

	return responses.Success(roleresponse.New(role))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manage); err != nil {
		return web.Fail(err)
	}

	role, err := usecases.From(r).Access.Roles.Find.Execute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Access.Roles.Delete.Execute(r, &role); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}
