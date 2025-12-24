package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// DocumentRepository defines the interface for document data access
type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.Document) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, docType *domain.DocumentType) ([]*domain.Document, error)
	GetByParentID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID) ([]*domain.Document, error)
	Search(ctx context.Context, userID uuid.UUID, query string, docType *domain.DocumentType) ([]*domain.Document, error)
	Update(ctx context.Context, doc *domain.Document) error
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteRecursive(ctx context.Context, id uuid.UUID) (int, int64, error) // Returns count and freed storage
	GetPath(ctx context.Context, id uuid.UUID) ([]*domain.Document, error)
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)
	GetTotalStorageByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
}

// MCPKeyRepository defines the interface for MCP key data access
type MCPKeyRepository interface {
	Create(ctx context.Context, key *domain.MCPKey) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.MCPKey, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.MCPKey, error)
	Update(ctx context.Context, key *domain.MCPKey) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateLastUsed(ctx context.Context, id uuid.UUID) error
}

// ActivityRepository defines the interface for activity data access
type ActivityRepository interface {
	Create(ctx context.Context, activity *domain.Activity) error
	GetByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType, limit, offset int) ([]*domain.Activity, error)
	CountByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType) (int, error)
	GetRequestHistory(ctx context.Context, userID uuid.UUID, days int) ([]*domain.Activity, error)
}

// IDEConnectionRepository defines the interface for IDE connection data access
type IDEConnectionRepository interface {
	Create(ctx context.Context, conn *domain.IDEConnection) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.IDEConnection, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.IDEConnection, error)
	GetByUserIDAndIDEID(ctx context.Context, userID uuid.UUID, ideID domain.IDEID) (*domain.IDEConnection, error)
	Update(ctx context.Context, conn *domain.IDEConnection) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// MCPSettingsRepository defines the interface for MCP settings data access
type MCPSettingsRepository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.MCPSettings, error)
	CreateOrUpdate(ctx context.Context, settings *domain.MCPSettings) error
}

// UsageStatsRepository defines the interface for usage statistics data access
type UsageStatsRepository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.UsageStats, error)
	CreateOrUpdate(ctx context.Context, stats *domain.UsageStats) error
	IncrementRequests(ctx context.Context, userID uuid.UUID, count int) error
	ResetPeriod(ctx context.Context, userID uuid.UUID) error
}

// GroupRepository defines the interface for group operations
type GroupRepository interface {
	Create(ctx context.Context, group *domain.Group, accountIDs []uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	ListByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Group, error)
	ListAll(ctx context.Context) ([]*domain.Group, error) // List all groups regardless of account
	Update(ctx context.Context, group *domain.Group) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddMember(ctx context.Context, member *domain.GroupMember) error
	RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error
	ListMembersByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMember, error)
	// Group-Account relationship methods
	AddGroupToAccount(ctx context.Context, groupID, accountID uuid.UUID) error
	RemoveGroupFromAccount(ctx context.Context, groupID, accountID uuid.UUID) error
	GetGroupAccountIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
	SetGroupAccounts(ctx context.Context, groupID uuid.UUID, accountIDs []uuid.UUID) error
}

// InviteRepository defines the interface for invite operations
type InviteRepository interface {
	Create(ctx context.Context, invite *domain.Invite) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Invite, error)
	GetByEmail(ctx context.Context, email string) ([]*domain.Invite, error)
	GetPendingByEmail(ctx context.Context, email string) ([]*domain.Invite, error)
	GetPendingByUserEmail(ctx context.Context, email string) ([]*domain.Invite, error) // Get pending invites for logged-in user
	GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Invite, error)
	GetByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.Invite, error)
	Update(ctx context.Context, invite *domain.Invite) error
	Delete(ctx context.Context, id uuid.UUID) error
	AcceptInvite(ctx context.Context, inviteID uuid.UUID) error
	RejectInvite(ctx context.Context, inviteID uuid.UUID) error // Reject invite (mark as cancelled)
}

// ProjectRepository defines the interface for project operations
type ProjectRepository interface {
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Project, error)
	GetByAccountIDAndSlug(ctx context.Context, accountID uuid.UUID, slug string) (*domain.Project, error)
	SlugExists(ctx context.Context, accountID uuid.UUID, slug string) (bool, error)
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// FolderRepository defines the interface for folder operations
type FolderRepository interface {
	Create(ctx context.Context, folder *domain.Folder) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Folder, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Folder, error)
	GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error)
	GetSyncedByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error)
	Update(ctx context.Context, folder *domain.Folder) error
	Delete(ctx context.Context, id uuid.UUID) error
	SyncFolderFromAccount(ctx context.Context, accountFolderID uuid.UUID, projectID uuid.UUID, accountID uuid.UUID, createdBy uuid.UUID) (*domain.Folder, error)
	DetachFolder(ctx context.Context, folderID uuid.UUID) error
	ReSyncFolder(ctx context.Context, folderID uuid.UUID) error
	// Drag-and-drop methods
	MoveFolder(ctx context.Context, folderID uuid.UUID, newParentFolderID *uuid.UUID, newDisplayOrder int) error
	UpdateFoldersOrder(ctx context.Context, folderOrders map[uuid.UUID]int) error
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)
	// Sharing methods
	ShareWithProjects(ctx context.Context, folderID uuid.UUID, projectIDs []uuid.UUID, sharedBy uuid.UUID) error
	UnshareWithProject(ctx context.Context, folderID uuid.UUID, projectID uuid.UUID) error
	GetSharedProjects(ctx context.Context, folderID uuid.UUID) ([]uuid.UUID, error)
	GetAvailableFoldersForProject(ctx context.Context, accountID uuid.UUID, projectID uuid.UUID) ([]*domain.Folder, error)
	IsSharedWithAnyProject(ctx context.Context, folderID uuid.UUID) (bool, error)
}

// RuleRepository defines the interface for rule operations
type RuleRepository interface {
	Create(ctx context.Context, rule *domain.Rule) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Rule, error)
	GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Rule, error)
	GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.Rule, error)
	Update(ctx context.Context, rule *domain.Rule) error
	Delete(ctx context.Context, id uuid.UUID) error
	// Drag-and-drop methods
	MoveRule(ctx context.Context, ruleID uuid.UUID, newFolderID *uuid.UUID, newDisplayOrder int) error
	UpdateRulesOrder(ctx context.Context, ruleOrders map[uuid.UUID]int) error
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)
}

// ProjectPermissionRepository defines the interface for project permission operations
type ProjectPermissionRepository interface {
	Create(ctx context.Context, permission *domain.ProjectPermission) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectPermission, error)
	GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectPermission, error)
	GetByProjectIDAndTarget(ctx context.Context, projectID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.ProjectPermission, error)
	Update(ctx context.Context, permission *domain.ProjectPermission) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// FolderPermissionRepository defines the interface for folder permission operations
type FolderPermissionRepository interface {
	Create(ctx context.Context, permission *domain.FolderPermission) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.FolderPermission, error)
	GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.FolderPermission, error)
	GetByFolderIDAndTarget(ctx context.Context, folderID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.FolderPermission, error)
	Update(ctx context.Context, permission *domain.FolderPermission) error
	Delete(ctx context.Context, id uuid.UUID) error
}
