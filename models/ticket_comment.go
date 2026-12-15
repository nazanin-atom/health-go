package models

import "time"

type TicketComment struct {
	ID          int64      `json:"id"`
	TicketID    int64      `json:"ticket_id"`
	ParentID    *int64     `json:"parent_id"`
	UserID      int64      `json:"user_id"`
	Body        string     `json:"body"`
	IsSystem    bool       `json:"is_system" db:",default"`
	SystemEvent *string    `json:"system_event"`
	DeletedAt   *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
