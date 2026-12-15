package models

import "time"

type Attachment struct {
	ID        int64     `json:"id"`
	TicketID  int64     `json:"-"`
	UserID    int64     `json:"-"`
	FilePath  string    `json:"-"`
	FileName  string    `json:"-"`
	FileSize  int64     `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
