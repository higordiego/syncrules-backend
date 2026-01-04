package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockProjectRepository is a mock implementation of ProjectRepository
type MockProjectRepository struct {
	Projects map[uuid.UUID]*domain.Project
	Error    error
}

// NewMockProjectRepository creates a new mock project repository
func NewMockProjectRepository() *MockProjectRepository {
	return &MockProjectRepository{
		Projects: make(map[uuid.UUID]*domain.Project),
	}
}

func (m *MockProjectRepository) Create(ctx context.Context, project *domain.Project) error {
	if m.Error != nil {
		return m.Error
	}
	m.Projects[project.ID] = project
	return nil
}

func (m *MockProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	project, ok := m.Projects[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return project, nil
}

func (m *MockProjectRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Project, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var projects []*domain.Project
	for _, project := range m.Projects {
		if project.AccountID == accountID {
			projects = append(projects, project)
		}
	}
	return projects, nil
}

func (m *MockProjectRepository) GetByAccountIDAndSlug(ctx context.Context, accountID uuid.UUID, slug string) (*domain.Project, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	for _, project := range m.Projects {
		if project.AccountID == accountID && project.Slug == slug {
			return project, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockProjectRepository) SlugExists(ctx context.Context, accountID uuid.UUID, slug string) (bool, error) {
	if m.Error != nil {
		return false, m.Error
	}
	for _, project := range m.Projects {
		if project.AccountID == accountID && project.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (m *MockProjectRepository) Update(ctx context.Context, project *domain.Project) error {
	if m.Error != nil {
		return m.Error
	}
	m.Projects[project.ID] = project
	return nil
}

func (m *MockProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Projects, id)
	return nil
}
