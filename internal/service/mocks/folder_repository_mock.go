package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockFolderRepository is a mock implementation of FolderRepository
type MockFolderRepository struct {
	Folders       map[uuid.UUID]*domain.Folder
	SharedFolders map[uuid.UUID]bool
	Error         error
}

// NewMockFolderRepository creates a new mock folder repository
func NewMockFolderRepository() *MockFolderRepository {
	return &MockFolderRepository{
		Folders: make(map[uuid.UUID]*domain.Folder),
	}
}

func (m *MockFolderRepository) Create(ctx context.Context, folder *domain.Folder) error {
	if m.Error != nil {
		return m.Error
	}
	m.Folders[folder.ID] = folder
	return nil
}

func (m *MockFolderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	folder, ok := m.Folders[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return folder, nil
}

func (m *MockFolderRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var folders []*domain.Folder
	for _, folder := range m.Folders {
		if folder.AccountID != nil && *folder.AccountID == accountID {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

func (m *MockFolderRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var folders []*domain.Folder
	for _, folder := range m.Folders {
		if folder.ProjectID != nil && *folder.ProjectID == projectID {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

func (m *MockFolderRepository) GetSyncedByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var folders []*domain.Folder
	for _, folder := range m.Folders {
		if folder.ProjectID != nil && *folder.ProjectID == projectID && folder.SyncStatus == domain.SyncStatusSynced {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

func (m *MockFolderRepository) Update(ctx context.Context, folder *domain.Folder) error {
	if m.Error != nil {
		return m.Error
	}
	m.Folders[folder.ID] = folder
	return nil
}

func (m *MockFolderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Folders, id)
	return nil
}

func (m *MockFolderRepository) SyncFolderFromAccount(ctx context.Context, accountFolderID uuid.UUID, projectID uuid.UUID, accountID uuid.UUID, createdBy uuid.UUID) (*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	// Not implemented in tests - this is dead code
	return nil, sql.ErrNoRows
}

func (m *MockFolderRepository) DetachFolder(ctx context.Context, folderID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	// Not implemented in tests - this is dead code
	return sql.ErrNoRows
}

func (m *MockFolderRepository) ReSyncFolder(ctx context.Context, folderID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	// Not implemented in tests - this is dead code
	return sql.ErrNoRows
}

func (m *MockFolderRepository) MoveFolder(ctx context.Context, folderID uuid.UUID, newParentFolderID *uuid.UUID, newDisplayOrder int) error {
	if m.Error != nil {
		return m.Error
	}
	folder, ok := m.Folders[folderID]
	if !ok {
		return sql.ErrNoRows
	}
	folder.ParentFolderID = newParentFolderID
	folder.DisplayOrder = newDisplayOrder
	return nil
}

func (m *MockFolderRepository) UpdateFoldersOrder(ctx context.Context, folderOrders map[uuid.UUID]int) error {
	if m.Error != nil {
		return m.Error
	}
	for id, order := range folderOrders {
		if folder, ok := m.Folders[id]; ok {
			folder.DisplayOrder = order
		}
	}
	return nil
}

func (m *MockFolderRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	count := 0
	for _, folder := range m.Folders {
		if folder.CreatedBy == userID {
			count++
		}
	}
	return count, nil
}

func (m *MockFolderRepository) ShareWithProjects(ctx context.Context, folderID uuid.UUID, projectIDs []uuid.UUID, sharedBy uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	// Implementation would go here
	return nil
}

func (m *MockFolderRepository) UnshareWithProject(ctx context.Context, folderID uuid.UUID, projectID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	// Implementation would go here
	return nil
}

func (m *MockFolderRepository) GetSharedProjects(ctx context.Context, folderID uuid.UUID) ([]uuid.UUID, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	// Implementation would go here
	return []uuid.UUID{}, nil
}

func (m *MockFolderRepository) GetAvailableFoldersForProject(ctx context.Context, accountID uuid.UUID, projectID uuid.UUID) ([]*domain.Folder, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	// Implementation would go here
	return []*domain.Folder{}, nil
}

func (m *MockFolderRepository) IsSharedWithAnyProject(ctx context.Context, folderID uuid.UUID) (bool, error) {
	if m.Error != nil {
		return false, m.Error
	}
	if m.SharedFolders != nil && m.SharedFolders[folderID] {
		return true, nil
	}
	return false, nil
}

// SetSharedFolder marks a folder as shared for testing
func (m *MockFolderRepository) SetSharedFolder(folderID uuid.UUID) {
	// This is a helper for tests - we'll track this in a map
	if m.SharedFolders == nil {
		m.SharedFolders = make(map[uuid.UUID]bool)
	}
	m.SharedFolders[folderID] = true
}
