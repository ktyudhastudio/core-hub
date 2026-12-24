package apikeys

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	keyresponse "app/responses/apikeys"
	"app/usecases"
	"app/utils/helpers/paging"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy}

type NewKey struct {
	Label         string `json:"label"`
	ExpiresInDays int    `json:"expires_in_days"`
	Persistent    bool   `json:"persistent"`
}

func (f *NewKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.ExpiresInDays, rule.Min(1), rule.Max(730)),
	)
}

type KeyChanges struct {
	Label string `json:"label"`
}

func (f *KeyChanges) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Label, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("api-keys read")); err != nil {
		return web.Fail(err)
	}

	keys, err := usecases.From(r).Auth.APIKeys.List.Execute(r, models.CurrentUser(r).ID, paging.Page(r))
	if err != nil {
		return web.Fail(err)
	}

	return responses.Paginated(keys, keyresponse.New)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("api-keys create")); err != nil {
		return web.Fail(err)
	}

	var form NewKey
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	key, token, err := usecases.From(r).Auth.APIKeys.Create.Execute(r, *models.CurrentUser(r), form.Label, form.ExpiresInDays, form.Persistent)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(keyresponse.NewCreated(key, token))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("api-keys read")); err != nil {
		return web.Fail(err)
	}

	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(keyresponse.New(key))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("api-keys update")); err != nil {
		return web.Fail(err)
	}

	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	var form KeyChanges
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Auth.APIKeys.Rename.Execute(r, &key, form.Label); err != nil {
		return web.Fail(err)
	}

	return responses.Success(keyresponse.New(key))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("api-keys delete")); err != nil {
		return web.Fail(err)
	}

	key, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := usecases.From(r).Auth.APIKeys.Revoke.Execute(r, &key); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}

func find(r *web.Request) (models.AccessToken, error) {
	id, err := r.PathInt("api_key")
	if err != nil {
		return models.AccessToken{}, err
	}

	return usecases.From(r).Auth.APIKeys.Find.Execute(r, models.CurrentUser(r).ID, id)
}
