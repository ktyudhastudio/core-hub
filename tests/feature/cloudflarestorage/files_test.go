package cloudflarestorage_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

func newClient(t *testing.T) *laraveltest.Client {
	t.Setenv("AWS_BUCKET", "test-bucket")

	return tests.SuperAdmin(t, laraveltest.FakeDisk("s3"))
}

func TestFilesCanBeManaged(t *testing.T) {
	client := newClient(t)

	client.Upload("/api/v1/cloudflare-storage/files", url.Values{},
		webtest.FakeImage("file", "foto.png", 20, 20)).
		AssertStatus(http.StatusCreated)

	client.GetJSON("/api/v1/cloudflare-storage/files").AssertOK()
}

func TestFileIsRequired(t *testing.T) {
	client := newClient(t)

	client.Upload("/api/v1/cloudflare-storage/files", url.Values{}).AssertStatus(http.StatusUnprocessableEntity)
}

func TestMissingFileIsNotFound(t *testing.T) {
	client := newClient(t)

	client.GetJSON("/api/v1/cloudflare-storage/files/nope.png").AssertStatus(http.StatusNotFound)
	client.DeleteJSON("/api/v1/cloudflare-storage/files/nope.png").AssertStatus(http.StatusNotFound)
}

func TestFoldersCanBeManaged(t *testing.T) {
	client := newClient(t)

	client.PostJSON("/api/v1/cloudflare-storage/folders", map[string]string{"name": "laporan"}).AssertStatus(http.StatusCreated)
	client.PostJSON("/api/v1/cloudflare-storage/folders", map[string]string{"name": "laporan"}).AssertStatus(http.StatusConflict)
	client.PostJSON("/api/v1/cloudflare-storage/folders", map[string]string{"name": "../x"}).AssertStatus(http.StatusUnprocessableEntity)
	client.GetJSON("/api/v1/cloudflare-storage/folders").AssertOK()

	client.Upload("/api/v1/cloudflare-storage/files", url.Values{"folder": {"laporan"}},
		webtest.FakeImage("file", "foto.png", 20, 20)).
		AssertStatus(http.StatusCreated)

	client.GetJSON("/api/v1/cloudflare-storage/folders/laporan").AssertOK()
	client.PutJSON("/api/v1/cloudflare-storage/folders/laporan", map[string]string{"name": "arsip"}).AssertOK()
	client.GetJSON("/api/v1/cloudflare-storage/folders/laporan").AssertStatus(http.StatusNotFound)
	client.DeleteJSON("/api/v1/cloudflare-storage/folders/arsip").AssertOK().AssertJSONPath("message", "Successfully.")
	client.GetJSON("/api/v1/cloudflare-storage/folders/arsip").AssertStatus(http.StatusNotFound)
}

func TestNestedFolders(t *testing.T) {
	client := newClient(t)
	base := "/api/v1/cloudflare-storage/folders"

	client.PostJSON(base, map[string]string{"name": "laporan/2026"}).AssertStatus(http.StatusCreated)
	client.PostJSON(base, map[string]string{"name": "laporan/../x"}).AssertStatus(http.StatusUnprocessableEntity)

	client.Upload("/api/v1/cloudflare-storage/files", url.Values{"folder": {"laporan/2026"}},
		webtest.FakeImage("file", "foto.png", 20, 20)).
		AssertStatus(http.StatusCreated)

	client.GetJSON(base + "?folder=laporan").AssertOK()
	client.GetJSON(base + "/laporan/2026").AssertOK()
	client.GetJSON("/api/v1/cloudflare-storage/files?folder=laporan&recursive=true").AssertOK()
	client.GetJSON(base + "/laporan/..").AssertStatus(http.StatusNotFound)

	client.PutJSON(base+"/laporan", map[string]string{"name": "laporan/2026/x"}).AssertStatus(http.StatusUnprocessableEntity)
	client.PutJSON(base+"/laporan", map[string]string{"name": "arsip"}).AssertOK()
	client.GetJSON(base + "/arsip/2026").AssertOK()
	client.DeleteJSON(base+"/arsip").AssertOK().AssertJSONPath("message", "Successfully.")
}

func TestUploadCanBeSignedForTheBucket(t *testing.T) {
	client := newClient(t)

	client.PostJSON("/api/v1/cloudflare-storage/uploads", map[string]string{"folder": "laporan", "extension": "webp"}).
		AssertStatus(http.StatusOK)

	client.PostJSON("/api/v1/cloudflare-storage/uploads", map[string]string{"name": "../x"}).
		AssertStatus(http.StatusUnprocessableEntity)
}
