// Package cloudflarestorage groups the use cases for the Cloudflare R2 bucket: files/ and folders/.
package cloudflarestorage

import (
	"app/usecases/cloudflarestorage/bucket"
	"app/usecases/cloudflarestorage/files"
	"app/usecases/cloudflarestorage/folders"
)

type Usecases struct {
	Files   files.Usecases
	Folders folders.Usecases
}

func New(bucketName, directory string) Usecases {
	access := bucket.Access{Configured: bucketName != "", Directory: directory}

	return Usecases{Files: files.New(access), Folders: folders.New(access)}
}
