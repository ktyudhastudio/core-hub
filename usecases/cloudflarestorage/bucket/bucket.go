// Package bucket is the shared access to the Cloudflare R2 bucket for the file and folder use cases.
package bucket

import (
	"errors"
	"path"

	"go.laravel.com/storage"
)

// DiskName is the S3-compatible disk that the AWS_* variables configure (pointed at R2 with AWS_ENDPOINT).
const DiskName = "s3"

var (
	ErrNotConfigured  = errors.New("AWS_BUCKET is not set")
	ErrFolderExists   = errors.New("folder already exists")
	ErrMoveIntoItself = errors.New("folder cannot be moved into itself")
)

type Access struct {
	Configured bool
	// Directory is the bucket prefix this API reads and writes (AWS_DIRECTORY).
	Directory string
}

func (a Access) Disk() (*storage.Disk, error) {
	if !a.Configured {
		return nil, ErrNotConfigured
	}

	return storage.Use(DiskName), nil
}

// DirOf is the bucket prefix of a folder; an empty folder is the root of Directory.
func (a Access) DirOf(folder string) string { return path.Join(a.Directory, folder) }

func (a Access) KeyOf(folder, name string) string { return path.Join(a.DirOf(folder), name) }
