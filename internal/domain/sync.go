package domain

import (
	"time"

	"github.com/google/uuid"
)

// IDEID represents an IDE identifier
type IDEID string

const (
	IDEIDVSCode        IDEID = "vscode"
	IDEIDCursor        IDEID = "cursor"
	IDEIDGitHubCopilot IDEID = "github-copilot"
	IDEIDJetBrains     IDEID = "jetbrains"
)

// IDEConnection represents an IDE connection
type IDEConnection struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"userId"`
	IDEID      IDEID      `json:"ideId"`
	Name       string     `json:"name"`
	Icon       string     `json:"icon"`
	Connected  bool       `json:"connected"`
	LastSync   *time.Time `json:"lastSync"`
	APIKey     *string    `json:"-"` // Encrypted
	WebhookURL *string    `json:"webhookUrl"`
	AutoSync   bool       `json:"autoSync"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// MCPSettings represents MCP sync settings
type MCPSettings struct {
	UserID     uuid.UUID  `json:"userId"`
	Configured bool       `json:"configured"`
	LastSync   *time.Time `json:"lastSync"`
	ServerURL  string     `json:"serverUrl"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// GetDefaultServerURL returns the default MCP server URL
func GetDefaultServerURL() string {
	return "https://mcp.syncrules.io"
}
