package domain

import (
	"time"

	"github.com/google/uuid"
)

// Group represents a user group that can be linked to multiple accounts
type Group struct {
	ID          uuid.UUID   `json:"id"`
	AccountIDs  []uuid.UUID `json:"accountIds"` // Multiple accounts this group belongs to
	Name        string      `json:"name"`
	Description *string     `json:"description,omitempty"`
	CreatedBy   uuid.UUID   `json:"createdBy"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

// GroupMember represents a user's membership in a group
type GroupMember struct {
	ID      uuid.UUID `json:"id"`
	GroupID uuid.UUID `json:"groupId"`
	UserID  uuid.UUID `json:"userId"`
	AddedBy uuid.UUID `json:"addedBy"`
	AddedAt time.Time `json:"addedAt"`
	// User information (populated when fetching members)
	UserName    string `json:"userName,omitempty"`
	UserEmail   string `json:"userEmail,omitempty"`
	UserPicture string `json:"userPicture,omitempty"`
}
