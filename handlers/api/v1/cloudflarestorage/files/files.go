package files

import (
	"errors"
	"io/fs"
	"net/http"
	"regexp"

	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/responses"
	storageresponse "app/responses/cloudflarestorage"
	"app/usecases"
)

var Resource = routing.Resource{Index: Index, Store: Store, Show: Show, Update: Update, Destroy: Destroy, Parameter: "file"}

// FolderPattern allows nested folders like "laporan/2026", each segment limited to safe characters so no ".." gets through.
const FolderPattern = `^[A-Za-z0-9_-]+(/[A-Za-z0-9_-]+)*$`

var folderRe = regexp.MustCompile(FolderPattern)

// ValidFolder reports whether a path value from the URL is a safe folder path.
func ValidFolder(folder string) bool { return folderRe.MatchString(folder) }

type Upload struct {
	File   *web.Upload `json:"file"`
	Folder string      `json:"folder"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(16384)),
		rule.Field(&f.Folder, rule.Max(255), rule.Regex(FolderPattern)),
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
		rule.Field(&f.Folder, rule.Max(255), rule.Regex(FolderPattern)),
	)
}

func filter(r *web.Request) (Filter, error) {
	return r.Query[Filter]()
}

func Index(r *web.Request) *web.Response {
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
	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := query.Folder

	file, err := usecases.From(r).CloudflareStorage.Files.Find.Execute(r, folder, r.PathValue("file"))
	if err != nil {
		return fail(err)
	}

	return responses.Success(storageresponse.New(file))
}

func Update(r *web.Request) *web.Response {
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
		return fail(err)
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
	query, err := filter(r)
	if err != nil {
		return web.Fail(err)
	}

	folder := query.Folder

	uc := usecases.From(r).CloudflareStorage.Files
	name := r.PathValue("file")

	if _, err := uc.Find.Execute(r, folder, name); err != nil {
		return fail(err)
	}

	if err := uc.Delete.Execute(r, folder, name); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func fail(err error) *web.Response {
	if errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
