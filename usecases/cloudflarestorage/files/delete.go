package files

import (
	"context"

	"app/usecases/cloudflarestorage/bucket"
)

type Delete struct{ bucket.Access }

func (u Delete) Execute(ctx context.Context, folder, name string) error {
	disk, err := u.Disk()
	if err != nil {
		return err
	}

	return disk.Delete(ctx, u.KeyOf(folder, name))
}
