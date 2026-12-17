package folders

import (
	"context"

	"app/usecases/cloudflarestorage/bucket"
)

type Create struct{ bucket.Access }

// Execute returns bucket.ErrFolderExists when the name is taken.
func (u Create) Execute(ctx context.Context, name string) error {
	disk, err := u.Disk()
	if err != nil {
		return err
	}

	exists, err := disk.DirectoryExists(ctx, u.DirOf(name))
	if err != nil {
		return err
	}
	if exists {
		return bucket.ErrFolderExists
	}

	return disk.MakeDirectory(ctx, u.DirOf(name))
}
