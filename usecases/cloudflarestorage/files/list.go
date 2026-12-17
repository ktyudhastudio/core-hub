package files

import (
	"context"
	"path"
	"strings"

	"app/usecases/cloudflarestorage/bucket"
)

type List struct{ bucket.Access }

// Execute lists the files directly inside folder, or with recursive also those in its subfolders.
func (u List) Execute(ctx context.Context, folder string, recursive bool) ([]File, error) {
	disk, err := u.Disk()
	if err != nil {
		return nil, err
	}

	keys := disk.Files(ctx, u.DirOf(folder))
	if recursive {
		keys = disk.AllFiles(ctx, u.DirOf(folder))
	}

	find := Find{u.Access}
	root := u.DirOf(folder) + "/"
	files := []File{}

	for key, err := range keys {
		if err != nil {
			return nil, err
		}

		// A file in a subfolder keeps its own folder path so it can be fetched or deleted by it.
		dir := folder
		if sub := path.Dir(strings.TrimPrefix(key, root)); sub != "." {
			dir = path.Join(folder, sub)
		}

		file, err := find.Execute(ctx, dir, path.Base(key))
		if err != nil {
			return nil, err
		}

		files = append(files, file)
	}

	return files, nil
}
