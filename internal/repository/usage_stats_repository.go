package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// usageStatsRepository implements UsageStatsRepository
type usageStatsRepository struct {
	db *database.PostgresDB
}

// NewUsageStatsRepository creates a new usage stats repository
func NewUsageStatsRepository(db *database.PostgresDB) UsageStatsRepository {
	return &usageStatsRepository{db: db}
}

func (r *usageStatsRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.UsageStats, error) {
	query := `
		SELECT user_id, files_used, requests_used, storage_used, period_start, period_end, updated_at
		FROM usage_stats
		WHERE user_id = $1
	`

	stats := &domain.UsageStats{}
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(
		&stats.UserID,
		&stats.FilesUsed,
		&stats.RequestsUsed,
		&stats.StorageUsed,
		&stats.PeriodStart,
		&stats.PeriodEnd,
		&stats.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default stats if not found
		now := time.Now()
		return &domain.UsageStats{
			UserID:        userID,
			FilesUsed:     0,
			FilesLimit:    0,
			RequestsUsed:  0,
			RequestsLimit: 0,
			StorageUsed:   0,
			StorageLimit:  0,
			PeriodStart:   now,
			PeriodEnd:     now.AddDate(0, 1, 0),
			UpdatedAt:     now,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get usage stats: %w", err)
	}

	return stats, nil
}

func (r *usageStatsRepository) CreateOrUpdate(ctx context.Context, stats *domain.UsageStats) error {
	query := `
		INSERT INTO usage_stats (user_id, files_used, requests_used, storage_used, period_start, period_end, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE SET
			files_used = EXCLUDED.files_used,
			requests_used = EXCLUDED.requests_used,
			storage_used = EXCLUDED.storage_used,
			period_start = EXCLUDED.period_start,
			period_end = EXCLUDED.period_end,
			updated_at = EXCLUDED.updated_at
	`

	stats.UpdatedAt = time.Now()

	_, err := r.db.DB().ExecContext(ctx, query,
		stats.UserID,
		stats.FilesUsed,
		stats.RequestsUsed,
		stats.StorageUsed,
		stats.PeriodStart,
		stats.PeriodEnd,
		stats.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create or update usage stats: %w", err)
	}

	return nil
}

func (r *usageStatsRepository) ResetPeriod(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE usage_stats
		SET files_used = 0, requests_used = 0, storage_used = 0,
		    period_start = NOW(), period_end = NOW() + INTERVAL '1 month',
		    updated_at = NOW()
		WHERE user_id = $1
	`

	_, err := r.db.DB().ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to reset period: %w", err)
	}

	return nil
}

func (r *usageStatsRepository) IncrementRequests(ctx context.Context, userID uuid.UUID, count int) error {
	query := `
		INSERT INTO usage_stats (user_id, requests_used, files_used, storage_used, period_start, period_end, updated_at)
		VALUES ($1, $2, 0, 0, NOW(), NOW() + INTERVAL '1 month', NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			requests_used = usage_stats.requests_used + $2,
			updated_at = NOW()
	`

	_, err := r.db.DB().ExecContext(ctx, query, userID, count)
	if err != nil {
		return fmt.Errorf("failed to increment requests: %w", err)
	}

	return nil
}
