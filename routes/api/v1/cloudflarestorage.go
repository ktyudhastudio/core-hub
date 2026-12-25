package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/cloudflarestorage/files"
	"app/handlers/api/v1/cloudflarestorage/folders"
	"app/handlers/api/v1/cloudflarestorage/uploads"
)

func cloudflareStorage(route *routing.Router) {
	route.Resource("cloudflare-storage/files", files.Resource)
	route.Resource("cloudflare-storage/folders", folders.Resource)
	route.Resource("cloudflare-storage/uploads", routing.Resource{Store: uploads.Store})
}
