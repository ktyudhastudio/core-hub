package folders

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/v1/cloudflarestorage/failure"
	"app/handlers/api/v1/cloudflarestorage/files"
	"app/models"
	"app/responses"
	storageresponse "app/responses/cloudflarestorage"
	"app/usecases"
	"app/utils/helpers/safepath"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy, Parameter: "folder..."}

// folder is the nested path from the URL; anything that is not a safe path is a 404.
func folder(r *web.Request) (string, bool) {
	name := r.PathValue("folder")
	return name, safepath.Valid(name)
}

type FolderName struct {
	Name string `json:"name"`
}

func (f *FolderName) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.Regex(safepath.Pattern)),
	)
}

// Index lists the folders inside ?folder=, or the root when it is empty.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-folders read")); err != nil {
		return web.Fail(err)
	}

	parent, err := r.Query[files.Filter]()
	if err != nil {
		return web.Fail(err)
	}

	names, err := usecases.From(r).CloudflareStorage.Folders.List.Execute(r, parent.Folder)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(names)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-folders create")); err != nil {
		return web.Fail(err)
	}

	var form FolderName
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	uc := usecases.From(r).CloudflareStorage.Folders

	if err := uc.Create.Execute(r, form.Name); err != nil {
		return failure.Fail(err)
	}

	created, err := uc.Find.Execute(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Created(storageresponse.NewFolder(created))
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-folders read")); err != nil {
		return web.Fail(err)
	}

	name, ok := folder(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	found, err := usecases.From(r).CloudflareStorage.Folders.Find.Execute(r, name)
	if err != nil {
		return failure.Fail(err)
	}

	return responses.Success(storageresponse.NewFolder(found))
}

// Update renames the folder and moves its files.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-folders rename")); err != nil {
		return web.Fail(err)
	}

	var form FolderName
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	from, ok := folder(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	uc := usecases.From(r).CloudflareStorage.Folders

	if err := uc.Rename.Execute(r, from, form.Name); err != nil {
		return failure.Fail(err)
	}

	renamed, err := uc.Find.Execute(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Success(storageresponse.NewFolder(renamed))
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.HasPermission("storage-folders delete")); err != nil {
		return web.Fail(err)
	}

	name, ok := folder(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	uc := usecases.From(r).CloudflareStorage.Folders

	if _, err := uc.Find.Execute(r, name); err != nil {
		return failure.Fail(err)
	}

	if err := uc.Delete.Execute(r, name); err != nil {
		return web.Fail(err)
	}

	return responses.Deleted()
}
