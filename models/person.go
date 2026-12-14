package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Person struct {
	ID        int64     `json:"id"`
	NCode     string    `json:"n_code"`
	FName     string    `json:"f_name"`
	LName     string    `json:"l_name"`
	UID       int64     `json:"u_id" db:"u_id"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Person) TableName() string {
	return "persons"
}

func (Person) RouteKeyName() string {
	return "n_code"
}

func ManagePersons() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}
