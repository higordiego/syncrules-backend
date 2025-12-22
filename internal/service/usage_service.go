package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// UsageService handles usage operations
type UsageService struct {
	usageStatsRepo repository.UsageStatsRepository
	userRepo       repository.UserRepository
	documentRepo   repository.DocumentRepository
}

// NewUsageService creates a new usage service
func NewUsageService(
	usageStatsRepo repository.UsageStatsRepository,
	userRepo repository.UserRepository,
	documentRepo repository.DocumentRepository,
) *UsageService {
	return &UsageService{
		usageStatsRepo: usageStatsRepo,
		userRepo:       userRepo,
		documentRepo:   documentRepo,
	}
}

// GetStats gets current usage statistics
func (s *UsageService) GetStats(ctx context.Context, userID uuid.UUID) (*domain.UsageStats, error) {
	// Get user to determine plan
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	planLimits := domain.GetPlanLimits(user.Plan)

	// Get current stats
	stats, err := s.usageStatsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Calculate real-time stats
	filesCount, _ := s.documentRepo.CountByUserID(ctx, userID)
	storageUsed, _ := s.documentRepo.GetTotalStorageByUserID(ctx, userID)

	stats.FilesUsed = filesCount
	stats.StorageUsed = storageUsed
	stats.FilesLimit = planLimits.FilesLimit
	stats.RequestsLimit = planLimits.RequestsLimit
	stats.StorageLimit = planLimits.StorageLimit

	return stats, nil
}

// GetLimits gets plan limits
func (s *UsageService) GetLimits(ctx context.Context, userID uuid.UUID) (*domain.PlanLimits, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	limits := domain.GetPlanLimits(user.Plan)
	return &limits, nil
}

// GetHistory gets usage history
func (s *UsageService) GetHistory(ctx context.Context, userID uuid.UUID, period string) ([]*domain.UsageStats, error) {
	// TODO: Implement usage history aggregation
	return nil, nil
}
