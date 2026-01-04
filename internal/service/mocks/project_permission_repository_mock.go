package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockProjectPermissionRepository is a mock implementation of ProjectPermissionRepository
type MockProjectPermissionRepository struct {
	Permissions map[uuid.UUID]*domain.ProjectPermission
	Error       error
}

// NewMockProjectPermissionRepository creates a new mock project permission repository
func NewMockProjectPermissionRepository() *MockProjectPermissionRepository {
	return &MockProjectPermissionRepository{
		Permissions: make(map[uuid.UUID]*domain.ProjectPermission),
	}
}

func (m *MockProjectPermissionRepository) Create(ctx context.Context, permission *domain.ProjectPermission) error {
	if m.Error != nil {
		return m.Error
	}
	m.Permissions[permission.ID] = permission
	return nil
}

func (m *MockProjectPermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	permission, ok := m.Permissions[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return permission, nil
}

func (m *MockProjectPermissionRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var result []*domain.ProjectPermission
	for _, permission := range m.Permissions {
		if permission.ProjectID == projectID {
			result = append(result, permission)
		}
	}
	return result, nil
}

func (m *MockProjectPermissionRepository) GetByProjectIDAndTarget(ctx context.Context, projectID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.ProjectPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	for _, permission := range m.Permissions {
		if permission.ProjectID == projectID && permission.TargetType == targetType && permission.TargetID == targetID {
			return permission, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockProjectPermissionRepository) Update(ctx context.Context, permission *domain.ProjectPermission) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Permissions[permission.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Permissions[permission.ID] = permission
	return nil
}

func (m *MockProjectPermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Permissions[id]; !ok {
		return sql.ErrNoRows
	}
	delete(m.Permissions, id)
	return nil
}
