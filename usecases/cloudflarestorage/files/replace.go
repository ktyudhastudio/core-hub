package files

import (
	"context"

	"go.laravel.com/web"

	"app/usecases/cloudflarestorage/bucket"
)

type Replace struct{ bucket.Access }

// Execute overwrites an existing file's contents, keeping its name.
func (u Replace) Execute(ctx context.Context, folder, name string, upload *web.Upload) error {
	disk, err := u.Disk()
	if err != nil {
		return err
	}

	_, err = upload.StoreAs(ctx, disk, u.DirOf(folder), name)
	return err
}
