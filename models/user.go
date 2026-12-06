package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           *string    `json:"email"`
	NationalID      *string    `json:"-"`
	Mobile          *string    `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsSuperAdmin    bool       `json:"is_super_admin" db:",default"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}
