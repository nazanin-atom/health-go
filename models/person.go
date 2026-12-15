package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Person struct {
	ID        int64      `json:"id"`
	NCode     string     `json:"n_code"`
	FName     string     `json:"f_name"`
	LName     string     `json:"l_name"`
	UID       int64      `json:"u_id" db:"u_id"`
	Phone     *string    `json:"phone"`
	BirthDate *time.Time `json:"-"`
	HireDate  *time.Time `json:"-"`
	Status    string     `json:"-" db:",default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Unit *Unit `json:"-" model:"belongs_to,foreign_key=u_id"`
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
