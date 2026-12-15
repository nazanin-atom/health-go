package models

import (
	"time"

	"go.laravel.com/db"
)

type HardwareAuditChange struct {
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

type HardwareAudit struct {
	ID         int64                           `json:"id"`
	HardwareID int64                           `json:"hardware_id"`
	UserID     *int64                          `json:"user_id"`
	Action     string                          `json:"action"`
	Changes    *db.JSON[[]HardwareAuditChange] `json:"changes"`
	Source     string                          `json:"source"`
	IPAddress  *string                         `json:"-"`
	UserAgent  *string                         `json:"-"`
	CreatedAt  time.Time                       `json:"created_at"`
	UpdatedAt  time.Time                       `json:"updated_at"`
}
