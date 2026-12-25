// Package files holds the use cases for files in the bucket, one action per file.
package files

import "app/usecases/cloudflarestorage/bucket"

// File describes one object in the bucket. URL is empty when the bucket has no public URL.
type File struct {
	// Folder is the folder path the file is in; empty for the root.
	Folder       string
	Name         string
	Size         int64
	ContentType  string
	LastModified string
	URL          string
}

type Usecases struct {
	List       List
	Find       Find
	Store      Store
	Replace    Replace
	SignUpload SignUpload
	Delete     Delete
}

func New(access bucket.Access) Usecases {
	return Usecases{
		List:       List{access},
		Find:       Find{access},
		Store:      Store{access},
		Replace:    Replace{access},
		SignUpload: SignUpload{access},
		Delete:     Delete{access},
	}
}
