package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type InitialSuperAdmin struct {
	Name       string
	NationalID string
	Password   string
}

type Services struct {
	InitialSuperAdmin InitialSuperAdmin
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		InitialSuperAdmin: InitialSuperAdmin{
			Name:       env.String("SUPERADMIN_NAME", ""),
			NationalID: env.String("SUPERADMIN_NATIONAL_ID", ""),
			Password:   env.String("SUPERADMIN_PASSWORD", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
