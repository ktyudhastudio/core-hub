package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/cloudflarestorage/files"
	"app/handlers/api/v1/cloudflarestorage/folders"
)

func cloudflareStorage(route *routing.Router) {
	route.Resource("cloudflare-storage/files", files.Resource)
	route.Resource("cloudflare-storage/folders", folders.Resource)
}
