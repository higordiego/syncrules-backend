package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestRuleService_MoveRule(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	ruleID := uuid.New()
	folderID1 := uuid.New()
	folderID2 := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name            string
		ruleID          uuid.UUID
		newFolderID     *uuid.UUID
		newDisplayOrder int
		userID          uuid.UUID
		setup           func(*mocks.MockRuleRepository, *mocks.MockFolderRepository)
		wantErr         bool
		errCode         domain.ErrorCode
	}{
		{
			name:            "move rule to new folder successfully",
			ruleID:          ruleID,
			newFolderID:     &folderID2,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					FolderID:  &folderID1,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				fr.Folders[folderID2] = &domain.Folder{
					ID:        folderID2,
					AccountID: &accountID,
					ProjectID: &projectID,
					Name:      "Target Folder",
					Path:      "/target",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:            "move rule to root successfully",
			ruleID:          ruleID,
			newFolderID:     nil,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					FolderID:  &folderID1,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:            "fail when rule not found",
			ruleID:          uuid.New(),
			newFolderID:     nil,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				// Rule not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:            "fail when target folder not found",
			ruleID:          ruleID,
			newFolderID:     func() *uuid.UUID { id := uuid.New(); return &id }(),
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:            "fail when trying to move account-level rule to project-level folder",
			ruleID:          ruleID,
			newFolderID:     &folderID2,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: nil, // Account-level rule
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				fr.Folders[folderID2] = &domain.Folder{
					ID:        folderID2,
					AccountID: &accountID,
					ProjectID: &projectID, // Project-level folder
					Name:      "Target Folder",
					Path:      "/target",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:            "fail when trying to move project-level rule to account-level folder",
			ruleID:          ruleID,
			newFolderID:     &folderID2,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID, // Project-level rule
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				fr.Folders[folderID2] = &domain.Folder{
					ID:        folderID2,
					AccountID: &accountID,
					ProjectID: nil, // Account-level folder
					Name:      "Target Folder",
					Path:      "/target",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:            "fail when rule and folder belong to different accounts",
			ruleID:          ruleID,
			newFolderID:     &folderID2,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				otherAccountID := uuid.New()
				fr.Folders[folderID2] = &domain.Folder{
					ID:        folderID2,
					AccountID: &otherAccountID,
					ProjectID: &projectID,
					Name:      "Target Folder",
					Path:      "/target",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:            "fail when rule and folder belong to different projects",
			ruleID:          ruleID,
			newFolderID:     &folderID2,
			newDisplayOrder: 0,
			userID:          userID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				otherProjectID := uuid.New()
				fr.Folders[folderID2] = &domain.Folder{
					ID:        folderID2,
					AccountID: &accountID,
					ProjectID: &otherProjectID,
					Name:      "Target Folder",
					Path:      "/target",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr, fr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			err := service.MoveRule(ctx, tt.ruleID, tt.newFolderID, tt.newDisplayOrder, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("MoveRule() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("MoveRule() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("MoveRule() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("MoveRule() unexpected error: %v", err)
				}
			}
		})
	}
}
