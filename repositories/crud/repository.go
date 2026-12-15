// Package crud is the base for repositories that only need plain CRUD.
package crud

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

type Repository[T any] struct {
	// RouteParam is the placeholder FromRoute reads, such as "user" in /users/{user}.
	RouteParam string
}

func (Repository[T]) Paginate(ctx context.Context, page pagination.Page) (*pagination.Paginator[T], error) {
	return model.Query[T]().OrderBy("id").Paginate(ctx, page)
}

func (Repository[T]) Create(ctx context.Context, record *T) error {
	return model.Create(ctx, record)
}

func (Repository[T]) Save(ctx context.Context, record *T) error {
	return model.Save(ctx, record)
}

func (Repository[T]) Delete(ctx context.Context, record *T) error {
	return model.Delete(ctx, record)
}

func (r Repository[T]) FromRoute(request model.Request) (T, error) {
	return model.FromRoute[T](request, r.RouteParam)
}
