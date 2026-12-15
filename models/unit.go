package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Unit struct {
	ID                int64     `json:"id"`
	Name              string    `json:"name"`
	ParentID          *int64    `json:"parent_id"`
	IsActive          bool      `json:"is_active" db:",default"`
	CanReceiveTickets bool      `json:"-" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Persons []Person `json:"-" model:"has_many,foreign_key=u_id"`
}

func ManageUnits() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}
