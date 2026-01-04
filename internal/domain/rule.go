package domain

import (
	"time"

	"github.com/google/uuid"
)

// Rule represents a rule file
type Rule struct {
	ID        uuid.UUID  `json:"id"`
	AccountID uuid.UUID  `json:"accountId"`
	ProjectID *uuid.UUID `json:"projectId,omitempty"`
	FolderID  *uuid.UUID `json:"folderId,omitempty"`
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Content   string     `json:"content"`
	CreatedBy uuid.UUID  `json:"createdBy"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"-"`
}
