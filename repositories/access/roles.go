package access

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/repositories/crud"
)

type Roles struct {
	crud.Repository[models.Role]
}

func NewRoles() Roles {
	return Roles{crud.Repository[models.Role]{RouteParam: "role"}}
}

func (Roles) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[models.Role], error) {
	return model.Query[models.Role]().With("permissions").OrderBy("id").Paginate(ctx, page)
}

func (Roles) FromRoute(r model.Request) (models.Role, error) {
	return model.Query[models.Role]().With("permissions").FromRoute(r, "role")
}
