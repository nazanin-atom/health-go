package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

const (
	APITokenAbilityTicketsRead  = "tickets:read"
	APITokenAbilityTicketsWrite = "tickets:write"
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
	CanAccessCalendar bool       `json:"can_access_calendar" db:",default"`
	CanAccessZabbix   bool       `json:"can_access_zabbix" db:",default"`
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

func (u *User) HasCalendarPermission() bool {
	return u.IsSuperAdmin || u.CanAccessCalendar
}

func (u *User) CanIssueAPITokenAbility(ability string) bool {
	switch ability {
	case APITokenAbilityNotificationsRead, APITokenAbilityNotificationsWrite:
		return true
	case APITokenAbilityCalendar, APITokenAbilityTodosRead, APITokenAbilityTodosWrite:
		return u.HasCalendarPermission()
	case APITokenAbilityTicketsRead, APITokenAbilityTicketsWrite, APITokenAbilityReportsRead:
		return u.IsSuperAdmin
	case APITokenAbilityHRRead:
		return u.IsSuperAdmin
	case APITokenAbilityTrafficRead:
		return u.HasZabbixPermission()
	default:
		return false
	}
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}

func ReadReports() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin && user.HasAPITokenAbility(APITokenAbilityReportsRead))
	}
}

func ReadHR() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin && user.HasAPITokenAbility(APITokenAbilityHRRead))
	}
}
