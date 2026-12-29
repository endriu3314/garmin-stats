package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activities"
	"app/handlers/activities/messages"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/activities", activities.Index).Name("activities.index")
	route.Get("/activities/{activity}", activities.Show).Name("activities.show")
	route.Get("/activities/{activity}/messages", messages.Index).Name("activities.messages.index")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
