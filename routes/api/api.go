package api

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/routes/api/service"
	v1 "app/routes/api/v1"
)

func Routes(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	v1.Register(route.Prefix("/v1").Name("api.v1."))
	service.WhatsApp(route.Prefix("/internal").Name("api.internal."))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
