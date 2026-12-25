package files

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"time"

	"app/usecases/cloudflarestorage/bucket"
)

type Find struct{ bucket.Access }

// Execute returns fs.ErrNotExist (wrapped) when the file is not in the bucket.
func (u Find) Execute(ctx context.Context, folder, name string) (File, error) {
	disk, err := u.Disk()
	if err != nil {
		return File{}, err
	}

	key := u.KeyOf(folder, name)

	meta, err := disk.Stat(ctx, key)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Through Cloudflare the first HEAD of a freshly uploaded object answers 403; the next one succeeds.
		meta, err = disk.Stat(ctx, key)
	}
	if err != nil {
		return File{}, err
	}

	// A private bucket answers AccessDenied to the plain URL, so sign one; fall back to the public URL.
	url, err := disk.TemporaryURL(ctx, key, time.Hour)
	if err != nil {
		url, _ = disk.URL(ctx, key)
	}

	return File{
		Folder:       folder,
		Name:         path.Base(key),
		Size:         meta.Size,
		ContentType:  meta.ContentType,
		LastModified: meta.LastModified.Format(time.RFC3339),
		URL:          url,
	}, nil
}
