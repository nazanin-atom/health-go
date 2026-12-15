package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	zabbixclient "app/services/zabbix"
)

type InitialSuperAdmin struct {
	Name       string
	NationalID string
	Password   string
}

type Services struct {
	InitialSuperAdmin InitialSuperAdmin
	Zabbix            zabbixclient.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		InitialSuperAdmin: InitialSuperAdmin{
			Name:       env.String("SUPERADMIN_NAME", ""),
			NationalID: env.String("SUPERADMIN_NATIONAL_ID", ""),
			Password:   env.String("SUPERADMIN_PASSWORD", ""),
		},
		Zabbix: zabbixclient.NewClient(env.String("ZABBIX_URL", ""), env.String("ZABBIX_TOKEN", "")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
