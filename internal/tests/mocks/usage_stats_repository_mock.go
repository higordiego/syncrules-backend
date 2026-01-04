package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockUsageStatsRepository is a mock implementation of UsageStatsRepository
type MockUsageStatsRepository struct {
	Stats map[uuid.UUID]*domain.UsageStats
	Error error
}

// NewMockUsageStatsRepository creates a new mock usage stats repository
func NewMockUsageStatsRepository() *MockUsageStatsRepository {
	return &MockUsageStatsRepository{
		Stats: make(map[uuid.UUID]*domain.UsageStats),
	}
}

func (m *MockUsageStatsRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.UsageStats, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	stats, ok := m.Stats[userID]
	if !ok {
		// Return default stats if not found
		return &domain.UsageStats{
			UserID: userID,
		}, nil
	}
	return stats, nil
}

func (m *MockUsageStatsRepository) CreateOrUpdate(ctx context.Context, stats *domain.UsageStats) error {
	if m.Error != nil {
		return m.Error
	}
	m.Stats[stats.UserID] = stats
	return nil
}

func (m *MockUsageStatsRepository) IncrementRequests(ctx context.Context, userID uuid.UUID, count int) error {
	if m.Error != nil {
		return m.Error
	}
	stats, ok := m.Stats[userID]
	if !ok {
		stats = &domain.UsageStats{UserID: userID}
		m.Stats[userID] = stats
	}
	stats.RequestsUsed += count
	return nil
}

func (m *MockUsageStatsRepository) ResetPeriod(ctx context.Context, userID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	stats, ok := m.Stats[userID]
	if !ok {
		return sql.ErrNoRows
	}
	stats.RequestsUsed = 0
	return nil
}
