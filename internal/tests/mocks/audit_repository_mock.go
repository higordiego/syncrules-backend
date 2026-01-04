package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// MockAuditLogRepository is a mock implementation of AuditLogRepository
type MockAuditLogRepository struct {
	Logs  map[uuid.UUID]*domain.AuditLog
	Error error
}

// NewMockAuditLogRepository creates a new mock audit log repository
func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		Logs: make(map[uuid.UUID]*domain.AuditLog),
	}
}

func (m *MockAuditLogRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	if m.Error != nil {
		return m.Error
	}
	m.Logs[log.ID] = log
	return nil
}

func (m *MockAuditLogRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	log, ok := m.Logs[id]
	if !ok {
		return nil, nil
	}
	return log, nil
}

func (m *MockAuditLogRepository) GetLogs(ctx context.Context, accountID *uuid.UUID, projectID *uuid.UUID, userID *uuid.UUID, action *domain.AuditAction, resourceType *domain.ResourceType, resourceID *uuid.UUID, limit, offset int) ([]*domain.AuditLog, int, error) {
	if m.Error != nil {
		return nil, 0, m.Error
	}
	var logs []*domain.AuditLog
	for _, log := range m.Logs {
		logs = append(logs, log)
	}
	return logs, len(logs), nil
}

func (m *MockAuditLogRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var logs []*domain.AuditLog
	for _, log := range m.Logs {
		if log.UserID != nil && *log.UserID == userID {
			logs = append(logs, log)
		}
	}
	return logs, nil
}

func (m *MockAuditLogRepository) GetByResource(ctx context.Context, resourceType domain.ResourceType, resourceID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var logs []*domain.AuditLog
	for _, log := range m.Logs {
		if log.ResourceType == resourceType && log.ResourceID != nil && *log.ResourceID == resourceID {
			logs = append(logs, log)
		}
	}
	return logs, nil
}

func (m *MockAuditLogRepository) GetByAction(ctx context.Context, action domain.AuditAction, limit, offset int) ([]*domain.AuditLog, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var logs []*domain.AuditLog
	for _, log := range m.Logs {
		if log.Action == action {
			logs = append(logs, log)
		}
	}
	return logs, nil
}

func (m *MockAuditLogRepository) Search(ctx context.Context, filters *repository.AuditLogFilters) ([]*domain.AuditLog, int, error) {
	if m.Error != nil {
		return nil, 0, m.Error
	}
	var logs []*domain.AuditLog
	for _, log := range m.Logs {
		logs = append(logs, log)
	}
	return logs, len(logs), nil
}

func (m *MockAuditLogRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	count := 0
	for _, log := range m.Logs {
		if log.UserID != nil && *log.UserID == userID {
			count++
		}
	}
	return count, nil
}
