// Package crud holds the base use cases for plain CRUD, one action per file.
package crud

import (
	"context"

	"go.laravel.com/pagination"
)

type Paginator[T any] interface {
	Paginate(context.Context, pagination.Page) (*pagination.Paginator[T], error)
}

type List[T any] struct {
	Repo Paginator[T]
}

func (u List[T]) Execute(ctx context.Context, page pagination.Page) (*pagination.Paginator[T], error) {
	return u.Repo.Paginate(ctx, page)
}
