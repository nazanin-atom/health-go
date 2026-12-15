package models

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type Notification struct {
	ID        uuid.UUID     `json:"id"`
	UserID    int64         `json:"-"`
	Type      string        `json:"type"`
	Title     string        `json:"title"`
	Body      *string       `json:"body"`
	Icon      string        `json:"icon" db:",default"`
	Color     string        `json:"color" db:",default"`
	URL       *string       `json:"url"`
	Data      *db.JSON[any] `json:"data"`
	DedupeKey *string       `json:"-"`
	IsRead    bool          `json:"is_read" db:",default"`
	ReadAt    *time.Time    `json:"read_at"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"-"`
	User      *User         `json:"-" model:"belongs_to"`
}

func ReadNotifications() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasAPITokenAbility(APITokenAbilityNotificationsRead))
	}
}

func WriteNotifications() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasAPITokenAbility(APITokenAbilityNotificationsWrite))
	}
}
