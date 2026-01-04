package domain

import (
	"time"

	"github.com/google/uuid"
)

// SyncStatus represents the sync status of a folder
type SyncStatus string

const (
	SyncStatusSynced   SyncStatus = "synced"   // Synced from account
	SyncStatusDetached SyncStatus = "detached" // Detached (local copy)
	SyncStatusLocal    SyncStatus = "local"    // Local to project
)

// FolderStatus represents the folder status
type FolderStatus string

const (
	FolderStatusReadOnly FolderStatus = "read-only" // Read-only (synced from account)
	FolderStatusEditable FolderStatus = "editable"  // Editable (local or detached)
)

// SourceOfTruth represents where the folder's source of truth is
type SourceOfTruth string

const (
	SourceOfTruthAccount SourceOfTruth = "account" // Account is source of truth
	SourceOfTruthProject SourceOfTruth = "project" // Project is source of truth
)

// Folder represents a folder (collection of rules)
type Folder struct {
	ID                 uuid.UUID     `json:"id"`
	AccountID          *uuid.UUID    `json:"accountId,omitempty"`      // nil if project-level
	ProjectID          *uuid.UUID    `json:"projectId,omitempty"`      // nil if account-level
	ParentFolderID     *uuid.UUID    `json:"parentFolderId,omitempty"` // nil if root folder
	Name               string        `json:"name"`
	Path               string        `json:"path"`
	SyncStatus         SyncStatus    `json:"syncStatus"`
	FolderStatus       FolderStatus  `json:"folderStatus"`
	InheritedFrom      *uuid.UUID    `json:"inheritedFrom,omitempty"` // Account ID if inherited
	SourceOfTruth      SourceOfTruth `json:"sourceOfTruth"`
	InheritPermissions bool          `json:"inheritPermissions"`
	DisplayOrder       int           `json:"displayOrder"` // Order for drag-and-drop
	CreatedBy          uuid.UUID     `json:"createdBy"`
	CreatedAt          time.Time     `json:"createdAt"`
	UpdatedAt          time.Time     `json:"updatedAt"`
}

// IsAccountLevel checks if folder is at account level
func (f *Folder) IsAccountLevel() bool {
	return f.AccountID != nil && f.ProjectID == nil
}

// IsProjectLevel checks if folder is at project level
func (f *Folder) IsProjectLevel() bool {
	return f.ProjectID != nil
}

// IsSynced checks if folder is synced from account
func (f *Folder) IsSynced() bool {
	return f.SyncStatus == SyncStatusSynced
}

// IsDetached checks if folder is detached (local copy)
func (f *Folder) IsDetached() bool {
	return f.SyncStatus == SyncStatusDetached
}

// IsLocal checks if folder is local to project
func (f *Folder) IsLocal() bool {
	return f.SyncStatus == SyncStatusLocal
}

// FolderPermission represents a permission for a folder
type FolderPermission struct {
	ID             uuid.UUID            `json:"id"`
	FolderID       uuid.UUID            `json:"folderId"`
	TargetType     PermissionTargetType `json:"targetType"`
	TargetID       uuid.UUID            `json:"targetId"`
	TargetName     string               `json:"targetName,omitempty"` // populated on read
	PermissionType PermissionType       `json:"permissionType"`
	GrantedBy      uuid.UUID            `json:"grantedBy"`
	GrantedAt      time.Time            `json:"grantedAt"`
}
