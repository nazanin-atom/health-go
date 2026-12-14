package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

type Hardware struct {
	ID          int64      `json:"id"`
	NCode       string     `json:"n_code"`
	PCName      string     `json:"pc_name"`
	Type        *string    `json:"type"`
	OS          *string    `json:"os"`
	IPValid     *string    `json:"ip_valid"`
	IPLocal     *string    `json:"ip_local"`
	MAC         *string    `json:"mac"`
	NetType     *string    `json:"net_type"`
	Switch      *string    `json:"switch"`
	Port        *string    `json:"port"`
	Shutdown    bool       `json:"shutdown" db:",default"`
	VLAN        *string    `json:"vlan"`
	Motherboard *string    `json:"motherboard"`
	CPU         *string    `json:"cpu"`
	RAM         *string    `json:"ram"`
	HDD         *string    `json:"hdd"`
	Comments    *string    `json:"comments"`
	Mark        bool       `json:"mark" db:",default"`
	CleanAt     *date.Date `json:"clean_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Hardware) TableName() string {
	return "hardwares"
}

func ManageHardware() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsSuperAdmin)
	}
}
