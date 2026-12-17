package cloudflarestorage

import "app/usecases/cloudflarestorage/folders"

type Folder struct {
	Name    string   `json:"name"`
	Folders []string `json:"folders"`
	Files   []File   `json:"files"`
}

func NewFolder(f folders.Folder) Folder {
	out := make([]File, len(f.Files))
	for i, file := range f.Files {
		out[i] = New(file)
	}

	return Folder{Name: f.Name, Folders: f.Folders, Files: out}
}
