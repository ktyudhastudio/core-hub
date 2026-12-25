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

type Upload struct {
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
}

func NewUpload(u files.Upload) Upload {
	headers := make(map[string]string, len(u.Headers))
	for key := range u.Headers {
		headers[key] = u.Headers.Get(key)
	}

	return Upload{Name: u.Name, URL: u.URL, Method: u.Method, Headers: headers}
}
