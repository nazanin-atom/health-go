package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

const (
	TicketStatusCreated   = "created"
	TicketStatusForwarded = "forwarded"
	TicketStatusAccepted  = "accepted"
	TicketStatusCompleted = "completed"
	TicketStatusRejected  = "rejected"

	TicketPriorityLow    = "low"
	TicketPriorityNormal = "normal"
	TicketPriorityUrgent = "urgent"
)

type Ticket struct {
	ID                int64      `json:"id"`
	TicketCode        string     `json:"ticket_code"`
	Subject           string     `json:"subject"`
	Content           string     `json:"content"`
	Priority          string     `json:"priority"`
	Status            string     `json:"status" db:",default"`
	UserID            *int64     `json:"user_id"`
	UnitID            int64      `json:"unit_id"`
	CurrentAssigneeID *int64     `json:"current_assignee_id"`
	Deadline          *date.Date `json:"deadline"`
	AcceptedAt        *time.Time `json:"accepted_at"`
	CompletedAt       *time.Time `json:"completed_at"`
	ArchivedAt        *time.Time `json:"archived_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (ticket Ticket) IsClosed() bool {
	return ticket.Status == TicketStatusCompleted || ticket.Status == TicketStatusRejected || ticket.ArchivedAt != nil
}

func ReadTickets() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasAPITokenAbility(APITokenAbilityTicketsRead))
	}
}

func WriteTickets() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasAPITokenAbility(APITokenAbilityTicketsWrite))
	}
}

func CreateTicket() auth.Ability[User] {
	return WriteTickets()
}
