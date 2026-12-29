package messages

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/fit"
)

type filters struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

func Index(r *web.Request) *web.Response {
	query := filters{Limit: 100}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	if query.Limit <= 0 {
		query.Limit = 100
	}
	files, err := actions.FindActivityFiles(services.From(r).ActivitiesDir, r.PathValue("activity"))
	if errors.Is(err, actions.ErrActivityNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(fit.InspectMessages(files, query.Type, max(0, query.Offset), min(500, query.Limit)))
}
