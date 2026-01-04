package domain

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a project within an account
type Project struct {
	ID                 uuid.UUID  `json:"id"`
	AccountID          uuid.UUID  `json:"accountId"`
	Name               string     `json:"name"`
	Slug               string     `json:"slug"`
	Description        *string    `json:"description"`
	InheritPermissions bool       `json:"inheritPermissions"`
	CreatedBy          uuid.UUID  `json:"createdBy"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	DeletedAt          *time.Time `json:"-"`
}

// ProjectPermission represents a permission for a project
type ProjectPermission struct {
	ID             uuid.UUID            `json:"id"`
	ProjectID      uuid.UUID            `json:"projectId"`
	TargetType     PermissionTargetType `json:"targetType"`
	TargetID       uuid.UUID            `json:"targetId"`
	PermissionType PermissionType       `json:"permissionType"`
	GrantedBy      uuid.UUID            `json:"grantedBy"`
	GrantedAt      time.Time            `json:"grantedAt"`
}

// PermissionTargetType represents the type of permission target
type PermissionTargetType string

const (
	PermissionTargetUser  PermissionTargetType = "user"
	PermissionTargetGroup PermissionTargetType = "group"
)

// PermissionType represents the type of permission
type PermissionType string

const (
	PermissionTypeRead  PermissionType = "read"
	PermissionTypeWrite PermissionType = "write"
	PermissionTypeAdmin PermissionType = "admin"
	PermissionTypeNone  PermissionType = "none"
)

// IsValid checks if the permission type is valid
func (p PermissionType) IsValid() bool {
	return p == PermissionTypeRead || p == PermissionTypeWrite || p == PermissionTypeAdmin || p == PermissionTypeNone
}

// GenerateSlug generates a URL-friendly slug from the project name
func GenerateProjectSlug(name string) string {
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
