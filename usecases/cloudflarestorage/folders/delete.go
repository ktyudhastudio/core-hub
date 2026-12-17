package folders

import (
	"context"

	"app/usecases/cloudflarestorage/bucket"
)

type Delete struct{ bucket.Access }

// Execute removes the folder and every file inside it.
func (u Delete) Execute(ctx context.Context, name string) error {
	disk, err := u.Disk()
	if err != nil {
		return err
	}

	return disk.DeleteDirectory(ctx, u.DirOf(name))
}
