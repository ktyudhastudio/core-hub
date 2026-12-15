package crud

import "context"

type Deleter[T any] interface {
	Delete(context.Context, *T) error
}

type Delete[T any] struct {
	Repo Deleter[T]
}

func (u Delete[T]) Execute(ctx context.Context, record *T) error {
	return u.Repo.Delete(ctx, record)
}
