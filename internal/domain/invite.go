package domain

import (
	"time"

	"github.com/google/uuid"
)

// InviteStatus represents the status of an invite
type InviteStatus string

const (
	InviteStatusPending   InviteStatus = "pending"
	InviteStatusAccepted  InviteStatus = "accepted"
	InviteStatusExpired   InviteStatus = "expired"
	InviteStatusCancelled InviteStatus = "cancelled"
)

// IsValid checks if the invite status is valid
func (s InviteStatus) IsValid() bool {
	return s == InviteStatusPending || s == InviteStatusAccepted || s == InviteStatusExpired || s == InviteStatusCancelled
}

// Invite represents an invitation to join an organization or group
type Invite struct {
	ID         uuid.UUID    `json:"id"`
	Email      string       `json:"email"`
	AccountID  *uuid.UUID   `json:"accountId,omitempty"`
	GroupID    *uuid.UUID   `json:"groupId,omitempty"`
	Role       AccountRole  `json:"role"`
	InvitedBy  uuid.UUID    `json:"invitedBy"`
	Status     InviteStatus `json:"status"`
	ExpiresAt  time.Time    `json:"expiresAt"`
	AcceptedAt *time.Time   `json:"acceptedAt,omitempty"`
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
}

// IsExpired checks if the invite has expired
func (i *Invite) IsExpired() bool {
	return time.Now().After(i.ExpiresAt)
}

// CanBeAccepted checks if the invite can be accepted
func (i *Invite) CanBeAccepted() bool {
	return i.Status == InviteStatusPending && !i.IsExpired()
}
