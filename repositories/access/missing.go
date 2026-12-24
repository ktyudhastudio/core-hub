package access

import (
	"context"

	"go.laravel.com/model"
)

// Missing reports whether any of the IDs has no row in the table.
func Missing[T any](ctx context.Context, ids []int64) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}

	found, err := model.Query[T]().WhereIn("id", ids).Count(ctx)

	return int(found) != len(ids), err
}
