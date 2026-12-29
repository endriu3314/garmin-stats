package compare

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/activities"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	dir := services.From(r).ActivitiesDir
	query := r.URL.Query()
	var left, right *activities.Detail
	for _, side := range []struct {
		param  string
		detail **activities.Detail
	}{{"a", &left}, {"b", &right}} {
		id := query.Get(side.param)
		if id == "" {
			continue
		}
		detail, err := activities.FindDetail(r, dir, id)
		if errors.Is(err, actions.ErrActivityNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		if err != nil {
			return web.Fail(err)
		}
		*side.detail = detail
	}

	rows, _, err := activities.ListRows(r, dir)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Activities/Compare", inertia.Props{"activities": rows, "left": left, "right": right})
}
