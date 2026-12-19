package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	APITokenAbilityCalendar           = "calendar"
	APITokenAbilityTodosRead          = "todos:read"
	APITokenAbilityTodosWrite         = "todos:write"
	APITokenAbilityNotificationsRead  = "notifications:read"
	APITokenAbilityNotificationsWrite = "notifications:write"
	APITokenAbilityReportsRead        = "reports:read"
	APITokenAbilityHRRead             = "hr:read"
)

type APIToken struct {
	ID        int64             `json:"id"`
	UserID    int64             `json:"user_id"`
	TokenHash string            `json:"-"`
	FamilyID  string            `json:"-"`
	Abilities db.JSON[[]string] `json:"abilities" db:",default"`
	ExpiresAt time.Time         `json:"expires_at"`
	RotatedAt *time.Time        `json:"-"`
	RevokedAt *time.Time        `json:"-"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
