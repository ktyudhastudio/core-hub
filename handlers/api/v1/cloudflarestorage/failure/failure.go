// Package failure turns Cloudflare R2 storage errors into HTTP responses, for the file and folder handlers alike.
package failure

import (
	"errors"
	"io/fs"
	"net/http"

	"go.laravel.com/web"

	"app/usecases/cloudflarestorage/bucket"
)

func Fail(err error) *web.Response {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, bucket.ErrFolderExists):
		return web.Abort(http.StatusConflict)
	case errors.Is(err, bucket.ErrMoveIntoItself):
		return web.Abort(http.StatusUnprocessableEntity)
	}

	return web.Fail(err)
}
