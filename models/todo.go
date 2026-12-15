package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Todo struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	StartAt     time.Time  `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
	IsCompleted bool       `json:"is_completed" db:",default"`
	UnitID      *int64     `json:"unit_id"`
	UserID      *int64     `json:"user_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Unit *Unit `json:"unit,omitzero" model:"belongs_to"`
}

func ReadTodos() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(
			user.HasCalendarPermission() &&
				user.HasAPITokenAbility(APITokenAbilityCalendar) &&
				(user.HasAPITokenAbility(APITokenAbilityTodosRead) || user.HasAPITokenAbility(APITokenAbilityTodosWrite)),
		)
	}
}

func WriteTodos() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(
			user.HasCalendarPermission() &&
				user.HasAPITokenAbility(APITokenAbilityCalendar) &&
				user.HasAPITokenAbility(APITokenAbilityTodosWrite),
		)
	}
}

func CreateTodo() auth.Ability[User] {
	return WriteTodos()
}
