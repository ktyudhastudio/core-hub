package files

import (
	"context"
	"path"

	"go.laravel.com/web"

	"app/usecases/cloudflarestorage/bucket"
)

type Store struct{ bucket.Access }

// Execute uploads the file under a generated name and returns that name.
func (u Store) Execute(ctx context.Context, folder string, upload *web.Upload) (string, error) {
	disk, err := u.Disk()
	if err != nil {
		return "", err
	}

	key, err := upload.Store(ctx, disk, u.DirOf(folder))
	if err != nil {
		return "", err
	}

	return path.Base(key), nil
}
