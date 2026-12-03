package routes

import (
	"app/handlers/hooks"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/hooklab/endpoints", hooks.Admin(hooks.Index))
	route.Post("/hooklab/endpoints", hooks.Admin(hooks.Store))
	route.Delete("/hooklab/endpoints/{endpoint}", hooks.Admin(hooks.Destroy))
	route.Get("/hooklab/endpoints/{endpoint}/requests", hooks.Admin(hooks.History))
	route.Get("/hooklab/endpoints/{endpoint}/requests/{request}", hooks.Admin(hooks.Show))
	route.Any("/hook/{token}", hooks.Capture)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
