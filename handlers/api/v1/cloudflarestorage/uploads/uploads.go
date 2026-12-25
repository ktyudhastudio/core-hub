// Package uploads hands out signed URLs so clients upload files straight to the bucket.
package uploads

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	storageresponse "app/responses/cloudflarestorage"
	"app/usecases"
	"app/utils/helpers/safepath"
)

type Request struct {
	Folder string `json:"folder"`
	// Name is an existing file to overwrite; empty uploads a new file under a generated name.
	Name string `json:"name"`
	// Extension of the new file, without the dot (e.g. "webp").
	Extension string `json:"extension"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Folder, rule.Max(255), rule.Regex(safepath.Pattern)),
		rule.Field(&f.Name, rule.Max(255), rule.Regex(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9]{1,10})?$`)),
		rule.Field(&f.Extension, rule.Max(10), rule.Regex(`^[A-Za-z0-9]*$`)),
	)
}

func Store(r *web.Request) *web.Response {
	var form Request
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	permission := "storage-files upload"
	if form.Name != "" {
		permission = "storage-files replace"
	}

	if err := auth.Authorize(r, models.HasPermission(permission)); err != nil {
		return web.Fail(err)
	}

	extension := ""
	if form.Extension != "" {
		extension = "." + form.Extension
	}

	upload, err := usecases.From(r).CloudflareStorage.Files.SignUpload.Execute(r, form.Folder, form.Name, extension)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(storageresponse.NewUpload(upload))
}
