package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// ActivityService handles activity operations
type ActivityService struct {
	activityRepo   repository.ActivityRepository
	usageStatsRepo repository.UsageStatsRepository
}

// NewActivityService creates a new activity service
func NewActivityService(
	activityRepo repository.ActivityRepository,
	usageStatsRepo repository.UsageStatsRepository,
) *ActivityService {
	return &ActivityService{
		activityRepo:   activityRepo,
		usageStatsRepo: usageStatsRepo,
	}
}

// ListActivities lists activities for a user
func (s *ActivityService) ListActivities(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType, page, limit int) ([]*domain.Activity, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit
	activities, err := s.activityRepo.GetByUserID(ctx, userID, activityType, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.activityRepo.CountByUserID(ctx, userID, activityType)
	if err != nil {
		return nil, 0, err
	}

	return activities, total, nil
}

// GetStats gets usage statistics for a user
func (s *ActivityService) GetStats(ctx context.Context, userID uuid.UUID) (*domain.UsageStats, error) {
	return s.usageStatsRepo.GetByUserID(ctx, userID)
}

// GetRequestHistory gets request history for charts
func (s *ActivityService) GetRequestHistory(ctx context.Context, userID uuid.UUID, days int) ([]*domain.Activity, error) {
	if days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}

	return s.activityRepo.GetRequestHistory(ctx, userID, days)
}
