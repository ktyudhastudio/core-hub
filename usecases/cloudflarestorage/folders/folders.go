// Package folders holds the use cases for folders (bucket prefixes), one action per file.
package folders

import (
	"app/usecases/cloudflarestorage/bucket"
	"app/usecases/cloudflarestorage/files"
)

// Folder is a prefix under the configured directory, with its direct subfolders and files. Name is the full path, such as "laporan/2026".
type Folder struct {
	Name    string
	Folders []string
	Files   []files.File
}

type Usecases struct {
	List   List
	Find   Find
	Create Create
	Rename Rename
	Delete Delete
}

func New(access bucket.Access) Usecases {
	return Usecases{
		List:   List{access},
		Find:   Find{access},
		Create: Create{access},
		Rename: Rename{access},
		Delete: Delete{access},
	}
}
