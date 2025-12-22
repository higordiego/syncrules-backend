package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AuditAction represents the type of action performed
type AuditAction string

const (
	// User actions
	AuditActionUserCreate AuditAction = "user.create"
	AuditActionUserRead   AuditAction = "user.read"
	AuditActionUserUpdate AuditAction = "user.update"
	AuditActionUserDelete AuditAction = "user.delete"
	AuditActionUserLogin  AuditAction = "user.login"
	AuditActionUserLogout AuditAction = "user.logout"

	// Document actions
	AuditActionDocumentCreate AuditAction = "document.create"
	AuditActionDocumentRead   AuditAction = "document.read"
	AuditActionDocumentUpdate AuditAction = "document.update"
	AuditActionDocumentDelete AuditAction = "document.delete"
	AuditActionDocumentMove   AuditAction = "document.move"
	AuditActionDocumentUpload AuditAction = "document.upload"

	// MCP Key actions
	AuditActionMCPKeyCreate   AuditAction = "mcp_key.create"
	AuditActionMCPKeyRead     AuditAction = "mcp_key.read"
	AuditActionMCPKeyUpdate   AuditAction = "mcp_key.update"
	AuditActionMCPKeyDelete   AuditAction = "mcp_key.delete"
	AuditActionMCPKeyValidate AuditAction = "mcp_key.validate"

	// Sync actions
	AuditActionSyncTrigger         AuditAction = "sync.trigger"
	AuditActionSyncSettingsUpdate  AuditAction = "sync.settings.update"
	AuditActionIDEConnectionCreate AuditAction = "ide_connection.create"
	AuditActionIDEConnectionUpdate AuditAction = "ide_connection.update"
	AuditActionIDEConnectionDelete AuditAction = "ide_connection.delete"

	// Authentication actions
	AuditActionAuthGoogleOAuth  AuditAction = "auth.google_oauth"
	AuditActionAuthRefresh      AuditAction = "auth.refresh"
	AuditActionAuthTokenInvalid AuditAction = "auth.token_invalid"

	// System actions
	AuditActionSystemError   AuditAction = "system.error"
	AuditActionSystemWarning AuditAction = "system.warning"
)

// ResourceType represents the type of resource
type ResourceType string

const (
	ResourceTypeUser          ResourceType = "user"
	ResourceTypeDocument      ResourceType = "document"
	ResourceTypeMCPKey        ResourceType = "mcp_key"
	ResourceTypeActivity      ResourceType = "activity"
	ResourceTypeIDEConnection ResourceType = "ide_connection"
	ResourceTypeMCPSettings   ResourceType = "mcp_settings"
	ResourceTypeUsageStats    ResourceType = "usage_stats"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID             uuid.UUID       `json:"id"`
	UserID         *uuid.UUID      `json:"userId"`
	Action         AuditAction     `json:"action"`
	ResourceType   ResourceType    `json:"resourceType"`
	ResourceID     *uuid.UUID      `json:"resourceId"`
	Method         string          `json:"method"`
	Endpoint       string          `json:"endpoint"`
	IPAddress      *string         `json:"ipAddress"`
	UserAgent      *string         `json:"userAgent"`
	RequestBody    json.RawMessage `json:"requestBody,omitempty"`
	ResponseStatus *int            `json:"responseStatus"`
	ResponseBody   json.RawMessage `json:"responseBody,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	ErrorMessage   *string         `json:"errorMessage,omitempty"`
	DurationMs     *int            `json:"durationMs"`
	CreatedAt      time.Time       `json:"createdAt"`
}

// AuditMetadata holds additional context for audit logs
type AuditMetadata struct {
	Changes    map[string]interface{} `json:"changes,omitempty"`    // Before/after values
	Before     map[string]interface{} `json:"before,omitempty"`     // State before change
	After      map[string]interface{} `json:"after,omitempty"`      // State after change
	Reason     string                 `json:"reason,omitempty"`     // Reason for action
	Source     string                 `json:"source,omitempty"`     // Source of action (API, admin, etc.)
	SessionID  string                 `json:"sessionId,omitempty"`  // Session identifier
	RequestID  string                 `json:"requestId,omitempty"`  // Request identifier for tracing
	Additional map[string]interface{} `json:"additional,omitempty"` // Any other relevant data
}

// ToJSON converts AuditMetadata to JSON
func (m *AuditMetadata) ToJSON() (json.RawMessage, error) {
	if m == nil {
		return nil, nil
	}
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), nil
}

// SanitizeRequestBody sanitizes sensitive data from request body
func SanitizeRequestBody(body json.RawMessage) json.RawMessage {
	// Remove sensitive fields like passwords, tokens, keys
	// This is a simplified version - in production, use a more robust sanitization
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return body
	}

	sensitiveFields := []string{"password", "token", "key", "secret", "apiKey", "accessToken", "refreshToken"}
	for _, field := range sensitiveFields {
		if _, exists := data[field]; exists {
			data[field] = "[REDACTED]"
		}
	}

	sanitized, _ := json.Marshal(data)
	return json.RawMessage(sanitized)
}
