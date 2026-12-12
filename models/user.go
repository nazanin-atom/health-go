package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Email             *string    `json:"email"`
	NationalID        *string    `json:"-"`
	Mobile            *string    `json:"-"`
	EmailVerifiedAt   *time.Time `json:"email_verified_at"`
	Password          string     `json:"-"`
	RememberToken     *string    `json:"-"`
	IsSuperAdmin      bool       `json:"is_super_admin" db:",default"`
	APITokenAbilities []string   `json:"-" db:"-"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) HasAPITokenAbility(ability string) bool {
	for _, tokenAbility := range u.APITokenAbilities {
		if tokenAbility == ability {
			return true
		}
	}

	return false
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}
