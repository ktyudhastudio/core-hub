package folders

import (
	"context"
	"io/fs"
	"strings"

	"app/usecases/cloudflarestorage/bucket"
)

type Rename struct{ bucket.Access }

// Execute moves the folder, its subfolders and its files to the new path, as object storage has no directory rename.
// It returns fs.ErrNotExist when from is missing, bucket.ErrFolderExists when to is taken,
// and bucket.ErrMoveIntoItself when to lies inside from.
func (u Rename) Execute(ctx context.Context, from, to string) error {
	disk, err := u.Disk()
	if err != nil {
		return err
	}

	if exists, err := disk.DirectoryExists(ctx, u.DirOf(from)); err != nil {
		return err
	} else if !exists {
		return fs.ErrNotExist
	}

	if from == to {
		return nil
	}

	if strings.HasPrefix(to, from+"/") {
		return bucket.ErrMoveIntoItself
	}

	if err := (Create{u.Access}).Execute(ctx, to); err != nil {
		return err
	}

	source := u.DirOf(from) + "/"

	for dir, err := range disk.AllDirectories(ctx, u.DirOf(from)) {
		if err != nil {
			return err
		}

		if err := disk.MakeDirectory(ctx, u.DirOf(to+"/"+strings.TrimPrefix(dir, source))); err != nil {
			return err
		}
	}

	for key, err := range disk.AllFiles(ctx, u.DirOf(from)) {
		if err != nil {
			return err
		}

		if err := disk.Move(ctx, key, u.DirOf(to+"/"+strings.TrimPrefix(key, source))); err != nil {
			return err
		}
	}

	return disk.DeleteDirectory(ctx, u.DirOf(from))
}
