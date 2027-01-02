package trends

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	trends, err := actions.LoadTrends(r, services.From(r).ActivitiesDir)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Trends/Index", inertia.Props{
		"activities":    trends.Activities,
		"personalBests": trends.PersonalBests,
		"skipped":       trends.Skipped,
	})
}
