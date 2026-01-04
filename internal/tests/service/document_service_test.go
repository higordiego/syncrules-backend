package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestDocumentService_CreateDocument(t *testing.T) {
	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}

	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = user

	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	content := "test content"
	doc := &domain.Document{
		Name:    "test.txt",
		Type:    domain.DocumentTypeFile,
		Content: &content,
	}

	err := service.CreateDocument(ctx, userID, doc)
	if err != nil {
		t.Errorf("CreateDocument() error = %v", err)
		return
	}
	if doc.ID == uuid.Nil {
		t.Errorf("CreateDocument() ID is nil")
	}
	if doc.UserID != userID {
		t.Errorf("CreateDocument() UserID = %v, want %v", doc.UserID, userID)
	}
}

func TestDocumentService_GetDocument(t *testing.T) {
	userID := uuid.New()
	docID := uuid.New()
	doc := &domain.Document{
		ID:     docID,
		UserID: userID,
		Name:   "test.txt",
		Type:   domain.DocumentTypeFile,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	got, err := service.GetDocument(ctx, userID, docID)
	if err != nil {
		t.Errorf("GetDocument() error = %v", err)
		return
	}
	if got.ID != docID {
		t.Errorf("GetDocument() ID = %v, want %v", got.ID, docID)
	}
}

func TestDocumentService_ListDocuments(t *testing.T) {
	userID := uuid.New()
	doc1 := &domain.Document{
		ID:     uuid.New(),
		UserID: userID,
		Name:   "doc1.txt",
		Type:   domain.DocumentTypeFile,
	}
	doc2 := &domain.Document{
		ID:     uuid.New(),
		UserID: userID,
		Name:   "doc2.txt",
		Type:   domain.DocumentTypeFile,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[doc1.ID] = doc1
	dr.Documents[doc2.ID] = doc2

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	docs, err := service.ListDocuments(ctx, userID, nil, nil)
	if err != nil {
		t.Errorf("ListDocuments() error = %v", err)
		return
	}
	if len(docs) != 2 {
		t.Errorf("ListDocuments() = %v docs, want 2", len(docs))
	}
}

func TestDocumentService_DeleteDocument(t *testing.T) {
	userID := uuid.New()
	docID := uuid.New()
	doc := &domain.Document{
		ID:     docID,
		UserID: userID,
		Name:   "test.txt",
		Type:   domain.DocumentTypeFile,
		Size:   100,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	count, freedStorage, err := service.DeleteDocument(ctx, userID, docID)
	if err != nil {
		t.Errorf("DeleteDocument() error = %v", err)
		return
	}
	if count != 1 {
		t.Errorf("DeleteDocument() count = %v, want 1", count)
	}
	if freedStorage != 100 {
		t.Errorf("DeleteDocument() freedStorage = %v, want 100", freedStorage)
	}
}

func TestDocumentService_GetDocumentPath(t *testing.T) {
	userID := uuid.New()
	parentID := uuid.New()
	docID := uuid.New()

	parent := &domain.Document{
		ID:     parentID,
		UserID: userID,
		Name:   "parent",
		Type:   domain.DocumentTypeFolder,
	}
	doc := &domain.Document{
		ID:       docID,
		UserID:   userID,
		Name:     "test.txt",
		Type:     domain.DocumentTypeFile,
		ParentID: &parentID,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[parentID] = parent
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	path, err := service.GetDocumentPath(ctx, userID, docID)
	if err != nil {
		t.Errorf("GetDocumentPath() error = %v", err)
		return
	}
	if len(path) != 2 {
		t.Errorf("GetDocumentPath() = %v items, want 2", len(path))
	}
}

func TestDocumentService_SearchDocuments(t *testing.T) {
	userID := uuid.New()
	doc := &domain.Document{
		ID:     uuid.New(),
		UserID: userID,
		Name:   "test.txt",
		Type:   domain.DocumentTypeFile,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[doc.ID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	docs, err := service.SearchDocuments(ctx, userID, "test", nil)
	if err != nil {
		t.Errorf("SearchDocuments() error = %v", err)
		return
	}
	if len(docs) != 1 {
		t.Errorf("SearchDocuments() = %v docs, want 1", len(docs))
	}
}

func TestDocumentService_CreateDocument_Unauthorized(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	parentID := uuid.New()
	parent := &domain.Document{
		ID:     parentID,
		UserID: otherUserID,
		Type:   domain.DocumentTypeFolder,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[parentID] = parent

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = &domain.User{ID: userID, Plan: domain.PlanFreemium}

	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	doc := &domain.Document{
		Name:     "test.txt",
		Type:     domain.DocumentTypeFile,
		ParentID: &parentID,
	}

	err := service.CreateDocument(ctx, userID, doc)
	if err == nil {
		t.Errorf("CreateDocument() expected error for unauthorized access")
		return
	}
	if appErr, ok := err.(*domain.AppError); ok {
		if appErr.Code != domain.ErrCodeForbidden {
			t.Errorf("CreateDocument() error code = %v, want %v", appErr.Code, domain.ErrCodeForbidden)
		}
	}
}

func TestDocumentService_GetDocument_NotFound(t *testing.T) {
	userID := uuid.New()
	docID := uuid.New()

	dr := mocks.NewMockDocumentRepository()
	dr.Error = sql.ErrNoRows

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	_, err := service.GetDocument(ctx, userID, docID)
	if err == nil {
		t.Errorf("GetDocument() expected error for not found")
		return
	}
	if appErr, ok := err.(*domain.AppError); ok {
		if appErr.Code != domain.ErrCodeNotFound {
			t.Errorf("GetDocument() error code = %v, want %v", appErr.Code, domain.ErrCodeNotFound)
		}
	}
}
