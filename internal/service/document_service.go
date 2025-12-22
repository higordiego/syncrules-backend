package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
	"github.com/syncrules/backend/internal/storage"
)

// DocumentService handles document operations
type DocumentService struct {
	documentRepo   repository.DocumentRepository
	activityRepo   repository.ActivityRepository
	usageStatsRepo repository.UsageStatsRepository
	userRepo       repository.UserRepository
	storage        storage.Storage
	config         *config.Config
}

// NewDocumentService creates a new document service
func NewDocumentService(
	documentRepo repository.DocumentRepository,
	activityRepo repository.ActivityRepository,
	usageStatsRepo repository.UsageStatsRepository,
	userRepo repository.UserRepository,
	cfg *config.Config,
	storageInstance storage.Storage,
) *DocumentService {
	return &DocumentService{
		documentRepo:   documentRepo,
		activityRepo:   activityRepo,
		usageStatsRepo: usageStatsRepo,
		userRepo:       userRepo,
		storage:        storageInstance,
		config:         cfg,
	}
}

// CreateDocument creates a new document or folder
func (s *DocumentService) CreateDocument(ctx context.Context, userID uuid.UUID, doc *domain.Document) error {
	// Check plan limits
	if err := s.checkPlanLimits(ctx, userID, doc); err != nil {
		return err
	}

	// Validate parent exists if provided
	if doc.ParentID != nil {
		parent, err := s.documentRepo.GetByID(ctx, *doc.ParentID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Parent folder not found")
		}
		if parent.UserID != userID {
			return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
		}
		if !parent.IsFolder() {
			return domain.NewAppError(domain.ErrCodeValidationError, "Parent must be a folder")
		}
	}

	// Calculate size
	if doc.IsFile() && doc.Content != nil {
		doc.CalculateSize()
	}

	// Create document
	doc.UserID = userID
	doc.ID = uuid.New()
	if err := s.documentRepo.Create(ctx, doc); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to create document").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeUpload, fmt.Sprintf("File \"%s\" uploaded", doc.Name), &domain.ActivityMetadata{
		DocumentID: &doc.ID,
		FileName:   &doc.Name,
	})

	// Update usage stats
	s.updateUsageStats(ctx, userID)

	return nil
}

// GetDocument gets a document by ID
func (s *DocumentService) GetDocument(ctx context.Context, userID, docID uuid.UUID) (*domain.Document, error) {
	doc, err := s.documentRepo.GetByID(ctx, docID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Document not found")
	}

	if doc.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	return doc, nil
}

// ListDocuments lists documents for a user
func (s *DocumentService) ListDocuments(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, docType *domain.DocumentType) ([]*domain.Document, error) {
	return s.documentRepo.GetByUserID(ctx, userID, parentID, docType)
}

// UpdateDocument updates a document
func (s *DocumentService) UpdateDocument(ctx context.Context, userID uuid.UUID, docID uuid.UUID, updates *domain.Document) error {
	// Get existing document
	doc, err := s.documentRepo.GetByID(ctx, docID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Document not found")
	}

	if doc.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Update fields
	if updates.Name != "" {
		doc.Name = updates.Name
	}
	if updates.Content != nil && doc.IsFile() {
		oldSize := doc.Size
		doc.Content = updates.Content
		doc.CalculateSize()

		// Check storage limit
		stats, err := s.usageStatsRepo.GetByUserID(ctx, userID)
		if err == nil {
			user, err := s.userRepo.GetByID(ctx, userID)
			if err == nil {
				planLimits := domain.GetPlanLimits(user.Plan)
				if !domain.IsUnlimitedStorage(planLimits.StorageLimit) {
					newStorage := stats.StorageUsed - oldSize + doc.Size
					if newStorage > planLimits.StorageLimit {
						return domain.NewAppError(domain.ErrCodeStorageFull, "Storage quota exceeded")
					}
				}
			}
		}
	}

	if err := s.documentRepo.Update(ctx, doc); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to update document").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeEdit, fmt.Sprintf("File \"%s\" updated", doc.Name), &domain.ActivityMetadata{
		DocumentID: &doc.ID,
		FileName:   &doc.Name,
	})

	// Update usage stats
	s.updateUsageStats(ctx, userID)

	return nil
}

// DeleteDocument deletes a document
func (s *DocumentService) DeleteDocument(ctx context.Context, userID, docID uuid.UUID) (int, int64, error) {
	// Get document
	doc, err := s.documentRepo.GetByID(ctx, docID)
	if err != nil {
		return 0, 0, domain.NewAppError(domain.ErrCodeNotFound, "Document not found")
	}

	if doc.UserID != userID {
		return 0, 0, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Delete recursively
	count, freedStorage, err := s.documentRepo.DeleteRecursive(ctx, docID)
	if err != nil {
		return 0, 0, domain.NewAppError(domain.ErrCodeInternal, "Failed to delete document").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeDelete, fmt.Sprintf("File \"%s\" deleted", doc.Name), &domain.ActivityMetadata{
		DocumentID: &doc.ID,
		FileName:   &doc.Name,
	})

	// Update usage stats
	s.updateUsageStats(ctx, userID)

	return count, freedStorage, nil
}

// GetDocumentPath gets the breadcrumb path for a document
func (s *DocumentService) GetDocumentPath(ctx context.Context, userID, docID uuid.UUID) ([]*domain.Document, error) {
	// Verify document belongs to user
	doc, err := s.documentRepo.GetByID(ctx, docID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Document not found")
	}

	if doc.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	return s.documentRepo.GetPath(ctx, docID)
}

// MoveDocument moves a document to a different parent
func (s *DocumentService) MoveDocument(ctx context.Context, userID, docID uuid.UUID, newParentID *uuid.UUID) error {
	// Get document
	doc, err := s.documentRepo.GetByID(ctx, docID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Document not found")
	}

	if doc.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Validate new parent
	if newParentID != nil {
		parent, err := s.documentRepo.GetByID(ctx, *newParentID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Parent folder not found")
		}
		if parent.UserID != userID {
			return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
		}
		if !parent.IsFolder() {
			return domain.NewAppError(domain.ErrCodeValidationError, "Parent must be a folder")
		}

		// Prevent circular reference
		path, err := s.documentRepo.GetPath(ctx, *newParentID)
		if err == nil {
			for _, p := range path {
				if p.ID == docID {
					return domain.NewAppError(domain.ErrCodeInvalidOperation, "Cannot move folder into itself or descendants")
				}
			}
		}
	}

	// Update parent
	doc.ParentID = newParentID
	if err := s.documentRepo.Update(ctx, doc); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to move document").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeEdit, fmt.Sprintf("File \"%s\" moved", doc.Name), &domain.ActivityMetadata{
		DocumentID: &doc.ID,
		FileName:   &doc.Name,
	})

	return nil
}

// SearchDocuments searches documents
func (s *DocumentService) SearchDocuments(ctx context.Context, userID uuid.UUID, query string, docType *domain.DocumentType) ([]*domain.Document, error) {
	return s.documentRepo.Search(ctx, userID, query, docType)
}

func (s *DocumentService) checkPlanLimits(ctx context.Context, userID uuid.UUID, doc *domain.Document) error {
	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "User not found")
	}

	planLimits := domain.GetPlanLimits(user.Plan)

	// Check file limit
	if doc.IsFile() && !domain.IsUnlimited(planLimits.FilesLimit) {
		stats, err := s.usageStatsRepo.GetByUserID(ctx, userID)
		if err == nil {
			if stats.FilesUsed >= planLimits.FilesLimit {
				return domain.NewAppError(domain.ErrCodeLimitExceeded, "File limit exceeded")
			}
		}
	}

	// Check storage limit
	if doc.IsFile() && doc.Content != nil && !domain.IsUnlimitedStorage(planLimits.StorageLimit) {
		doc.CalculateSize()
		stats, err := s.usageStatsRepo.GetByUserID(ctx, userID)
		if err == nil {
			if stats.StorageUsed+doc.Size > planLimits.StorageLimit {
				return domain.NewAppError(domain.ErrCodeStorageFull, "Storage quota exceeded")
			}
		}
	}

	return nil
}

func (s *DocumentService) logActivity(ctx context.Context, userID uuid.UUID, activityType domain.ActivityType, description string, metadata *domain.ActivityMetadata) {
	metadataJSON, err := metadata.ToJSON()
	if err != nil {
		return
	}

	activity := &domain.Activity{
		ID:          uuid.New(),
		UserID:      userID,
		Type:        activityType,
		Description: description,
		Metadata:    metadataJSON,
		Timestamp:   time.Now(),
	}

	_ = s.activityRepo.Create(ctx, activity)
}

func (s *DocumentService) updateUsageStats(ctx context.Context, userID uuid.UUID) {
	// Calculate real-time stats
	filesCount, _ := s.documentRepo.CountByUserID(ctx, userID)
	storageUsed, _ := s.documentRepo.GetTotalStorageByUserID(ctx, userID)

	stats, _ := s.usageStatsRepo.GetByUserID(ctx, userID)
	stats.FilesUsed = filesCount
	stats.StorageUsed = storageUsed

	_ = s.usageStatsRepo.CreateOrUpdate(ctx, stats)
}
