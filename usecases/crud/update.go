package crud

import "context"

type Saver[T any] interface {
	Save(context.Context, *T) error
}

type Update[T any] struct {
	Repo Saver[T]
}

func (u Update[T]) Execute(ctx context.Context, record *T) error {
	return u.Repo.Save(ctx, record)
}
