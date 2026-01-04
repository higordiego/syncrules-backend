package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockMCPSettingsRepository is a mock implementation of MCPSettingsRepository
type MockMCPSettingsRepository struct {
	Settings map[uuid.UUID]*domain.MCPSettings
	Error    error
}

// NewMockMCPSettingsRepository creates a new mock MCP settings repository
func NewMockMCPSettingsRepository() *MockMCPSettingsRepository {
	return &MockMCPSettingsRepository{
		Settings: make(map[uuid.UUID]*domain.MCPSettings),
	}
}

func (m *MockMCPSettingsRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.MCPSettings, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	settings, ok := m.Settings[userID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return settings, nil
}

func (m *MockMCPSettingsRepository) CreateOrUpdate(ctx context.Context, settings *domain.MCPSettings) error {
	if m.Error != nil {
		return m.Error
	}
	m.Settings[settings.UserID] = settings
	return nil
}
