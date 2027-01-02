package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	ActivitiesDir string
	SleepDir      string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		ActivitiesDir: env.String("ACTIVITIES_DIR", "activities"),
		SleepDir:      env.String("SLEEP_DIR", "sleep"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
