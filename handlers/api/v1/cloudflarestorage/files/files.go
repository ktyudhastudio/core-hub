package files

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/cloudflarestorage/failure"
	"app/models"
	"app/responses"
	storageresponse "app/responses/cloudflarestorage"
	"app/usecases"
	"app/utils/helpers/safepath"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy, Parameter: "file"}

type Upload struct {
	File   *web.Upload `json:"file"`
	Folder string      `json:"folder"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(16384)),
		rule.Field(&f.Folder, rule.Max(255), rule.Regex(safepath.Pattern)),
	)
}

// Filter picks the folder with ?folder= (empty means the root) and, for the file list, ?recursive=true.
type Filter struct {
	Folder string `json:"folder"`
	// Recursive makes the file list include the subfolders; only Index reads it.
	Recursive bool `json:"recursive"`
}

func (f *Filter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Folder, rule.Max(255), rule.Regex(safepath.Pattern)),
	)
}

func filter(r *web.Request) (Filter, error) {
	return r.Query[Filter]()
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-files read")); err != nil {
		return web.Fail(err)
	}

	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	files, err := usecases.From(r).CloudflareStorage.Files.List.Execute(r, query.Folder, query.Recursive)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(responses.Collection(files, storageresponse.New))
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-files upload")); err != nil {
		return web.Fail(err)
	}

	var form Upload
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	uc := usecases.From(r).CloudflareStorage.Files

	name, err := uc.Store.Execute(r, form.Folder, form.File)
	if err != nil {
		return web.Fail(err)
	}

	file, err := uc.Find.Execute(r, form.Folder, name)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(storageresponse.New(file))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-files read")); err != nil {
		return web.Fail(err)
	}

	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := query.Folder

	file, err := usecases.From(r).CloudflareStorage.Files.Find.Execute(r, folder, r.PathValue("file"))
	if err != nil {
		return failure.Fail(err)
	}

	return responses.Success(storageresponse.New(file))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-files replace")); err != nil {
		return web.Fail(err)
	}

	var form Upload
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := query.Folder

	uc := usecases.From(r).CloudflareStorage.Files
	name := r.PathValue("file")

	if _, err := uc.Find.Execute(r, folder, name); err != nil {
		return failure.Fail(err)
	}

	if err := uc.Replace.Execute(r, folder, name, form.File); err != nil {
		return web.Fail(err)
	}

	file, err := uc.Find.Execute(r, folder, name)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(storageresponse.New(file))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-files delete")); err != nil {
		return web.Fail(err)
	}

	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := query.Folder

	uc := usecases.From(r).CloudflareStorage.Files
	name := r.PathValue("file")

	if _, err := uc.Find.Execute(r, folder, name); err != nil {
		return failure.Fail(err)
	}

	if err := uc.Delete.Execute(r, folder, name); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}
