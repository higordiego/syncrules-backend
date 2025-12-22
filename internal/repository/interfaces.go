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
	ResetPeriod(ctx context.Context, userID uuid.UUID) error
}
