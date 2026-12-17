package cloudflarestorage

import "app/usecases/cloudflarestorage/files"

type File struct {
	Folder       string `json:"folder"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
	LastModified string `json:"last_modified"`
	URL          string `json:"url"`
}

func New(f files.File) File {
	return File(f)
}
