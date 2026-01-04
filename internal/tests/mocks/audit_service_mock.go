package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockAuditService is a mock implementation that can be used in tests
// Since we can't import service here (circular dependency), we'll create a simple wrapper
type MockAuditService struct {
	auditRepo *MockAuditLogRepository
}

// NewMockAuditService creates a new mock audit service
func NewMockAuditService() *MockAuditService {
	return &MockAuditService{
		auditRepo: NewMockAuditLogRepository(),
	}
}

// LogSimple logs a simple operation
func (m *MockAuditService) LogSimple(ctx context.Context, userID *uuid.UUID, action domain.AuditAction, resourceType domain.ResourceType, resourceID *uuid.UUID, metadata *domain.AuditMetadata) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Method:       "INTERNAL",
		Endpoint:     "internal",
		CreatedAt:    domain.AuditLog{}.CreatedAt, // Will be set by Create
	}
	return m.auditRepo.Create(ctx, auditLog)
}
