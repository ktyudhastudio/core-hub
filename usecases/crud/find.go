package crud

import "go.laravel.com/model"

type Finder[T any] interface {
	FromRoute(model.Request) (T, error)
}

type Find[T any] struct {
	Repo Finder[T]
}

func (u Find[T]) Execute(r model.Request) (T, error) {
	return u.Repo.FromRoute(r)
}
