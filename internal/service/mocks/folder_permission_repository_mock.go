package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockFolderPermissionRepository is a mock implementation of FolderPermissionRepository
type MockFolderPermissionRepository struct {
	Permissions map[uuid.UUID]*domain.FolderPermission
	Error       error
}

// NewMockFolderPermissionRepository creates a new mock folder permission repository
func NewMockFolderPermissionRepository() *MockFolderPermissionRepository {
	return &MockFolderPermissionRepository{
		Permissions: make(map[uuid.UUID]*domain.FolderPermission),
	}
}

func (m *MockFolderPermissionRepository) Create(ctx context.Context, permission *domain.FolderPermission) error {
	if m.Error != nil {
		return m.Error
	}
	m.Permissions[permission.ID] = permission
	return nil
}

func (m *MockFolderPermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.FolderPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	permission, ok := m.Permissions[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return permission, nil
}

func (m *MockFolderPermissionRepository) GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.FolderPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var result []*domain.FolderPermission
	for _, permission := range m.Permissions {
		if permission.FolderID == folderID {
			result = append(result, permission)
		}
	}
	return result, nil
}

func (m *MockFolderPermissionRepository) GetByFolderIDAndTarget(ctx context.Context, folderID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.FolderPermission, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	for _, permission := range m.Permissions {
		if permission.FolderID == folderID && permission.TargetType == targetType && permission.TargetID == targetID {
			return permission, nil
		}
	}
	// Return nil, nil when not found (not sql.ErrNoRows) as the service checks for nil
	return nil, nil
}

func (m *MockFolderPermissionRepository) Update(ctx context.Context, permission *domain.FolderPermission) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Permissions[permission.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Permissions[permission.ID] = permission
	return nil
}

func (m *MockFolderPermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Permissions[id]; !ok {
		return sql.ErrNoRows
	}
	delete(m.Permissions, id)
	return nil
}
