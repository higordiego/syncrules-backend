package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockDocumentRepository is a mock implementation of DocumentRepository
type MockDocumentRepository struct {
	Documents map[uuid.UUID]*domain.Document
	Error     error
}

// NewMockDocumentRepository creates a new mock document repository
func NewMockDocumentRepository() *MockDocumentRepository {
	return &MockDocumentRepository{
		Documents: make(map[uuid.UUID]*domain.Document),
	}
}

func (m *MockDocumentRepository) Create(ctx context.Context, doc *domain.Document) error {
	if m.Error != nil {
		return m.Error
	}
	m.Documents[doc.ID] = doc
	return nil
}

func (m *MockDocumentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	doc, ok := m.Documents[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return doc, nil
}

func (m *MockDocumentRepository) GetByUserID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, docType *domain.DocumentType) ([]*domain.Document, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var docs []*domain.Document
	for _, doc := range m.Documents {
		if doc.UserID == userID {
			if parentID == nil || (doc.ParentID != nil && *doc.ParentID == *parentID) {
				if docType == nil || doc.Type == *docType {
					docs = append(docs, doc)
				}
			}
		}
	}
	return docs, nil
}

func (m *MockDocumentRepository) GetByParentID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID) ([]*domain.Document, error) {
	return m.GetByUserID(ctx, userID, parentID, nil)
}

func (m *MockDocumentRepository) Search(ctx context.Context, userID uuid.UUID, query string, docType *domain.DocumentType) ([]*domain.Document, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var docs []*domain.Document
	for _, doc := range m.Documents {
		if doc.UserID == userID {
			if docType == nil || doc.Type == *docType {
				docs = append(docs, doc)
			}
		}
	}
	return docs, nil
}

func (m *MockDocumentRepository) Update(ctx context.Context, doc *domain.Document) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Documents[doc.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Documents[doc.ID] = doc
	return nil
}

func (m *MockDocumentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Documents, id)
	return nil
}

func (m *MockDocumentRepository) DeleteRecursive(ctx context.Context, id uuid.UUID) (int, int64, error) {
	if m.Error != nil {
		return 0, 0, m.Error
	}
	doc, ok := m.Documents[id]
	if !ok {
		return 0, 0, sql.ErrNoRows
	}
	count := 1
	freedStorage := doc.Size
	delete(m.Documents, id)
	// Simple recursive delete - delete children
	for _, d := range m.Documents {
		if d.ParentID != nil && *d.ParentID == id {
			count++
			freedStorage += d.Size
			delete(m.Documents, d.ID)
		}
	}
	return count, freedStorage, nil
}

func (m *MockDocumentRepository) GetPath(ctx context.Context, id uuid.UUID) ([]*domain.Document, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var path []*domain.Document
	doc, ok := m.Documents[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	path = append(path, doc)
	current := doc
	for current.ParentID != nil {
		parent, ok := m.Documents[*current.ParentID]
		if !ok {
			break
		}
		path = append([]*domain.Document{parent}, path...)
		current = parent
	}
	return path, nil
}

func (m *MockDocumentRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	count := 0
	for _, doc := range m.Documents {
		if doc.UserID == userID && doc.IsFile() {
			count++
		}
	}
	return count, nil
}

func (m *MockDocumentRepository) GetTotalStorageByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	var total int64
	for _, doc := range m.Documents {
		if doc.UserID == userID && doc.IsFile() {
			total += doc.Size
		}
	}
	return total, nil
}
