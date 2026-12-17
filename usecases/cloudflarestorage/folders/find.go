package folders

import (
	"context"
	"io/fs"

	"app/usecases/cloudflarestorage/bucket"
	"app/usecases/cloudflarestorage/files"
)

type Find struct{ bucket.Access }

// Execute returns fs.ErrNotExist (wrapped) when the folder is not in the bucket.
func (u Find) Execute(ctx context.Context, name string) (Folder, error) {
	disk, err := u.Disk()
	if err != nil {
		return Folder{}, err
	}

	exists, err := disk.DirectoryExists(ctx, u.DirOf(name))
	if err != nil {
		return Folder{}, err
	}
	if !exists {
		return Folder{}, fs.ErrNotExist
	}

	children, err := List{u.Access}.Execute(ctx, name)
	if err != nil {
		return Folder{}, err
	}

	list, err := files.List{Access: u.Access}.Execute(ctx, name, false)
	if err != nil {
		return Folder{}, err
	}

	return Folder{Name: name, Folders: children, Files: list}, nil
}
