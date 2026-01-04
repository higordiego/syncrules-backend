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

func TestDocumentService_UpdateDocument(t *testing.T) {
	userID := uuid.New()
	docID := uuid.New()
	content := "original content"
	doc := &domain.Document{
		ID:      docID,
		UserID:  userID,
		Name:    "test.txt",
		Type:    domain.DocumentTypeFile,
		Content: &content,
		Size:    100,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	us.Stats[userID] = &domain.UsageStats{UserID: userID, StorageUsed: 100}

	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = &domain.User{ID: userID, Plan: domain.PlanFreemium}

	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	newContent := "updated content"
	updates := &domain.Document{
		Name:    "updated.txt",
		Content: &newContent,
	}

	err := service.UpdateDocument(ctx, userID, docID, updates)
	if err != nil {
		t.Errorf("UpdateDocument() error = %v", err)
		return
	}
	if doc.Name != "updated.txt" {
		t.Errorf("UpdateDocument() Name = %v, want updated.txt", doc.Name)
	}
}

func TestDocumentService_MoveDocument(t *testing.T) {
	userID := uuid.New()
	docID := uuid.New()
	parentID := uuid.New()
	newParentID := uuid.New()

	parent := &domain.Document{
		ID:     parentID,
		UserID: userID,
		Type:   domain.DocumentTypeFolder,
	}
	newParent := &domain.Document{
		ID:     newParentID,
		UserID: userID,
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
	dr.Documents[newParentID] = newParent
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	err := service.MoveDocument(ctx, userID, docID, &newParentID)
	if err != nil {
		t.Errorf("MoveDocument() error = %v", err)
		return
	}
	if doc.ParentID == nil || *doc.ParentID != newParentID {
		t.Errorf("MoveDocument() ParentID = %v, want %v", doc.ParentID, newParentID)
	}
}

func TestDocumentService_MoveDocument_Unauthorized(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	docID := uuid.New()
	newParentID := uuid.New()

	newParent := &domain.Document{
		ID:     newParentID,
		UserID: otherUserID,
		Type:   domain.DocumentTypeFolder,
	}
	doc := &domain.Document{
		ID:     docID,
		UserID: userID,
		Name:   "test.txt",
		Type:   domain.DocumentTypeFile,
	}

	dr := mocks.NewMockDocumentRepository()
	dr.Documents[newParentID] = newParent
	dr.Documents[docID] = doc

	ar := mocks.NewMockActivityRepository()
	us := mocks.NewMockUsageStatsRepository()
	ur := mocks.NewMockUserRepository()
	storage := mocks.NewMockStorage()
	cfg := &config.Config{}

	service := svc.NewDocumentService(dr, ar, us, ur, cfg, storage)
	ctx := context.Background()

	err := service.MoveDocument(ctx, userID, docID, &newParentID)
	if err == nil {
		t.Errorf("MoveDocument() expected error for unauthorized access")
		return
	}
	if appErr, ok := err.(*domain.AppError); ok {
		if appErr.Code != domain.ErrCodeForbidden {
			t.Errorf("MoveDocument() error code = %v, want %v", appErr.Code, domain.ErrCodeForbidden)
		}
	}
}

func TestDocumentService_UpdateDocument_NotFound(t *testing.T) {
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

	updates := &domain.Document{Name: "updated.txt"}
	err := service.UpdateDocument(ctx, userID, docID, updates)
	if err == nil {
		t.Errorf("UpdateDocument() expected error for not found")
		return
	}
	if appErr, ok := err.(*domain.AppError); ok {
		if appErr.Code != domain.ErrCodeNotFound {
			t.Errorf("UpdateDocument() error code = %v, want %v", appErr.Code, domain.ErrCodeNotFound)
		}
	}
}
