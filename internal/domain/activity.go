package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ActivityType represents the type of activity
type ActivityType string

const (
	ActivityTypeUpload  ActivityType = "upload"
	ActivityTypeFolder  ActivityType = "folder"
	ActivityTypeKey     ActivityType = "key"
	ActivityTypeEdit    ActivityType = "edit"
	ActivityTypeDelete  ActivityType = "delete"
	ActivityTypeSync    ActivityType = "sync"
	ActivityTypeRequest ActivityType = "request"
)

// Activity represents a user activity log entry
type Activity struct {
	ID          uuid.UUID       `json:"id"`
	UserID      uuid.UUID       `json:"userId"`
	Type        ActivityType    `json:"type"`
	Description string          `json:"description"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	Timestamp   time.Time       `json:"timestamp"`
}

// ActivityMetadata holds additional context for activities
type ActivityMetadata struct {
	DocumentID *uuid.UUID `json:"documentId,omitempty"`
	FileName   *string    `json:"fileName,omitempty"`
	KeyID      *uuid.UUID `json:"keyId,omitempty"`
	IDEID      *string    `json:"ideId,omitempty"`
}

// ToJSON converts ActivityMetadata to JSON
func (m *ActivityMetadata) ToJSON() (json.RawMessage, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), nil
}
