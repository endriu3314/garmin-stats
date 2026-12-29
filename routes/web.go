package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activities"
	"app/handlers/compare"
	"app/handlers/trends"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/activities", activities.Index).Name("activities.index")
	route.Get("/activities/{activity}", activities.Show).Name("activities.show")
	route.Get("/compare", compare.Show).Name("activities.compare")
	route.Get("/trends", trends.Index).Name("trends.index")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
