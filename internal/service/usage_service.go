package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// UsageService handles usage operations
type UsageService struct {
	usageStatsRepo repository.UsageStatsRepository
	userRepo       repository.UserRepository
	documentRepo   repository.DocumentRepository
	ruleRepo       repository.RuleRepository
	folderRepo     repository.FolderRepository
	activityRepo   repository.ActivityRepository
}

// NewUsageService creates a new usage service
func NewUsageService(
	usageStatsRepo repository.UsageStatsRepository,
	userRepo repository.UserRepository,
	documentRepo repository.DocumentRepository,
	ruleRepo repository.RuleRepository,
	folderRepo repository.FolderRepository,
	activityRepo repository.ActivityRepository,
) *UsageService {
	return &UsageService{
		usageStatsRepo: usageStatsRepo,
		userRepo:       userRepo,
		documentRepo:   documentRepo,
		ruleRepo:       ruleRepo,
		folderRepo:     folderRepo,
		activityRepo:   activityRepo,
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
	// filesCount, _ := s.documentRepo.CountByUserID(ctx, userID)
	// storageUsed, _ := s.documentRepo.GetTotalStorageByUserID(ctx, userID)

	rulesCount, _ := s.ruleRepo.CountByUserID(ctx, userID)
	// For now we don't sum storage size from rules, assuming checking limits based on count is enough for MVP
	// Or we can query DB for sum of size.
	// Or we can query DB for sum of size.
	storageUsed := int64(0)

	// We use rules count as "Files Usage"
	filesCount := rulesCount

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
	// Default to 30 days
	days := 30
	if period == "7d" {
		days = 7
	} else if period == "90d" {
		days = 90
	}

	// 1. Get current limits and stats to fill in missing pieces
	currentStats, err := s.GetStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Get request history from activity log
	activities, err := s.activityRepo.GetRequestHistory(ctx, userID, days)
	if err != nil {
		return nil, err
	}

	// 3. Aggregate requests by day
	requestsByDay := make(map[string]int)
	for _, activity := range activities {
		date := activity.Timestamp.Format("2006-01-02")
		requestsByDay[date]++
	}

	// 4. Build history series
	result := make([]*domain.UsageStats, 0, days)
	now := time.Now()

	for i := days - 1; i >= 0; i-- {
		targetDate := now.AddDate(0, 0, -i)
		dateStr := targetDate.Format("2006-01-02")

		reqCount := requestsByDay[dateStr]

		// For history, we'll assume files count and storage are relatively stable
		// or just show the current snapshot value for every day as a baseline
		stat := &domain.UsageStats{
			UserID:        userID,
			FilesUsed:     currentStats.FilesUsed,
			FilesLimit:    currentStats.FilesLimit,
			RequestsUsed:  reqCount,
			RequestsLimit: currentStats.RequestsLimit,
			StorageUsed:   currentStats.StorageUsed,
			StorageLimit:  currentStats.StorageLimit,
			PeriodStart:   targetDate, // Using the specific day as the "period"
			PeriodEnd:     targetDate,
			UpdatedAt:     targetDate,
		}
		result = append(result, stat)
	}

	return result, nil
}

// IncrementRequests increments usage request count
func (s *UsageService) IncrementRequests(ctx context.Context, userID uuid.UUID, count int) error {
	return s.usageStatsRepo.IncrementRequests(ctx, userID, count)
}
