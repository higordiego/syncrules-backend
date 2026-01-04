package domain

import (
	"time"

	"github.com/google/uuid"
)

// MCPKeyScope represents the scope of an MCP key
type MCPKeyScope string

const (
	MCPKeyScopeAllProjects MCPKeyScope = "all_projects"
	MCPKeyScopeAccount     MCPKeyScope = "account"
	MCPKeyScopeProject     MCPKeyScope = "project"
)

// MCPKey represents an MCP API key
type MCPKey struct {
	ID           uuid.UUID   `json:"id"`
	UserID       uuid.UUID   `json:"userId"`
	Name         string      `json:"name"`
	KeyEncrypted string      `json:"-"`   // Encrypted key value
	KeyHash      string      `json:"-"`   // Hash for validation
	KeyMasked    string      `json:"key"` // Masked key for display
	Description  *string     `json:"description"`
	Scope        MCPKeyScope `json:"scope"`
	AccountID    *uuid.UUID  `json:"accountId,omitempty"`  // Single account (deprecated, use AccountIDs)
	AccountIDs   []uuid.UUID `json:"accountIds,omitempty"` // Multiple accounts
	ProjectID    *uuid.UUID  `json:"projectId,omitempty"`  // Single project (deprecated, use ProjectIDs)
	ProjectIDs   []uuid.UUID `json:"projectIds,omitempty"` // Multiple projects
	LastUsed     *time.Time  `json:"lastUsed"`
	CreatedAt    time.Time   `json:"createdAt"`
	UpdatedAt    time.Time   `json:"updatedAt"`
}

// MaskKey masks the key for display (shows first 4 and last 4 characters)
func MaskKey(key string) string {
	if len(key) <= 8 {
		return "SK-xxxx"
	}
	return key[:4] + "••••" + key[len(key)-4:]
}

// ValidateKeyFormat validates the key format
func ValidateKeyFormat(key string) bool {
	if len(key) < 20 || len(key) > 100 {
		return false
	}
	// Key must start with "SK-"
	if len(key) < 3 || key[:3] != "SK-" {
		return false
	}
	return true
}

// NormalizeKey adds "SK-" prefix if missing
func NormalizeKey(key string) string {
	if len(key) >= 3 && key[:3] == "SK-" {
		return key
	}
	return "SK-" + key
}
