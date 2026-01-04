package domain

import (
	"time"

	"github.com/google/uuid"
)

// Account represents an organization/enterprise/tenant
type Account struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedBy uuid.UUID  `json:"createdBy"`
	Plan      Plan       `json:"plan"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"-"`
}

// AccountMember represents a user's membership in an account
type AccountMember struct {
	ID        uuid.UUID   `json:"id"`
	AccountID uuid.UUID   `json:"accountId"`
	UserID    uuid.UUID   `json:"userId"`
	Role      AccountRole `json:"role"`
	CreatedAt time.Time   `json:"createdAt"`
	// User information (populated when fetching members)
	UserName    string `json:"userName,omitempty"`
	UserEmail   string `json:"userEmail,omitempty"`
	UserPicture string `json:"userPicture,omitempty"`
}

// AccountRole represents the role of a user in an account
type AccountRole string

const (
	AccountRoleOwner  AccountRole = "owner"
	AccountRoleAdmin  AccountRole = "admin"
	AccountRoleMember AccountRole = "member"
)

// IsValid checks if the account role is valid
func (r AccountRole) IsValid() bool {
	return r == AccountRoleOwner || r == AccountRoleAdmin || r == AccountRoleMember
}

// CanManageAccount checks if the role can manage account settings
func (r AccountRole) CanManageAccount() bool {
	return r == AccountRoleOwner || r == AccountRoleAdmin
}

// CanManageProjects checks if the role can manage projects
func (r AccountRole) CanManageProjects() bool {
	return r == AccountRoleOwner || r == AccountRoleAdmin
}

// GenerateSlug generates a URL-friendly slug from the account name
func GenerateAccountSlug(name string) string {
	// Simple slug generation - in production, use a proper slug library
	slug := ""
	for _, char := range name {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			slug += string(char)
		} else if char >= 'A' && char <= 'Z' {
			slug += string(char + 32) // Convert to lowercase
		} else if char == ' ' || char == '-' {
			slug += "-"
		}
	}
	return slug
}
