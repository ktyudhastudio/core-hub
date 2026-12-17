package folders

import (
	"context"
	"path"

	"app/usecases/cloudflarestorage/bucket"
)

type List struct{ bucket.Access }

// Execute returns the names of the folders directly inside parent; an empty parent is the root.
func (u List) Execute(ctx context.Context, parent string) ([]string, error) {
	disk, err := u.Disk()
	if err != nil {
		return nil, err
	}

	names := []string{}

	for dir, err := range disk.Directories(ctx, u.DirOf(parent)) {
		if err != nil {
			return nil, err
		}

		names = append(names, path.Base(dir))
	}

	return names, nil
}
