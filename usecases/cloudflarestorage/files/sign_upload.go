package files

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"app/usecases/cloudflarestorage/bucket"
)

// UploadLifetime is how long a signed upload URL stays valid.
const UploadLifetime = 15 * time.Minute

type SignUpload struct{ bucket.Access }

// Upload is a signed request the client sends straight to the bucket, so the file never passes through the app.
type Upload struct {
	Name    string
	URL     string
	Method  string
	Headers http.Header
}

// Execute signs an upload into folder. An empty name picks a random one (keeping extension, e.g. ".webp");
// a given name overwrites that file.
func (u SignUpload) Execute(ctx context.Context, folder, name, extension string) (Upload, error) {
	disk, err := u.Disk()
	if err != nil {
		return Upload{}, err
	}

	if name == "" {
		random := make([]byte, 20)
		if _, err := rand.Read(random); err != nil {
			return Upload{}, err
		}

		name = hex.EncodeToString(random) + extension
	}

	signed, err := disk.TemporaryUploadURL(ctx, u.KeyOf(folder, name), UploadLifetime)
	if err != nil {
		return Upload{}, err
	}

	return Upload{Name: name, URL: signed.URL, Method: signed.Method, Headers: signed.Header}, nil
}
