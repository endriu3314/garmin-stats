package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	ActivitiesDir string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		ActivitiesDir: env.String("ACTIVITIES_DIR", "activities"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
