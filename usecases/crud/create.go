package crud

import "context"

type Creator[T any] interface {
	Create(context.Context, *T) error
}

type Create[T any] struct {
	Repo Creator[T]
}

func (u Create[T]) Execute(ctx context.Context, record *T) error {
	return u.Repo.Create(ctx, record)
}
