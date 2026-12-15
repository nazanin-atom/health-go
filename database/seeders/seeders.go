package seeders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/nationalid"
)

var All = []laravel.Seeder{
	{Name: "superadmin", Run: superadmin},
	{Name: "zabbix-devices", Run: zabbixDevices},
}

func superadmin(ctx context.Context) error {
	credentials := services.From(ctx).InitialSuperAdmin
	name := strings.TrimSpace(credentials.Name)
	nationalID := nationalid.Normalize(credentials.NationalID)
	password := credentials.Password

	if name == "" || nationalID == "" || password == "" {
		return errors.New("set SUPERADMIN_NAME, SUPERADMIN_NATIONAL_ID, and SUPERADMIN_PASSWORD before seeding")
	}
	if !nationalid.IsValid(nationalID) {
		return errors.New("SUPERADMIN_NATIONAL_ID must be a valid 10-digit Iranian national ID")
	}
	if utf8.RuneCountInString(password) < 12 {
		return errors.New("SUPERADMIN_PASSWORD must be at least 12 characters")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user, created, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"national_id": nationalID},
		db.Values{
			"name":           name,
			"password":       hashed,
			"is_super_admin": true,
		},
	)
	if err != nil {
		return err
	}
	if !created && !user.IsSuperAdmin {
		return fmt.Errorf("the user configured by SUPERADMIN_NATIONAL_ID already exists without superadmin access")
	}

	return nil
}
