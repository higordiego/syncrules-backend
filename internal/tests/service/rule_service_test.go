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

func TestRuleService_CreateRule(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name    string
		req     svc.CreateRuleRequest
		setup   func(*mocks.MockRuleRepository, *mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create rule with folder ID (project-level)",
			req: svc.CreateRuleRequest{
				AccountID: &accountID, // Need to provide accountID for validation
				FolderID:  &folderID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name: "create rule with folder ID (account-level)",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				FolderID:  &folderID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name: "create rule with project ID",
			req: svc.CreateRuleRequest{
				ProjectID: &projectID, // Don't provide AccountID - it will be inferred from project
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name: "create rule with account ID only",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: false,
		},
		{
			name: "fail when name is empty",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				Name:      "",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when path is empty",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				Name:      "Test Rule",
				Path:      "",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when content is empty",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when neither account nor project provided",
			req: svc.CreateRuleRequest{
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when both account and project provided",
			req: svc.CreateRuleRequest{
				AccountID: &accountID,
				ProjectID: &projectID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when folder not found",
			req: svc.CreateRuleRequest{
				AccountID: &accountID, // Need AccountID for validation
				FolderID:  &folderID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail when project not found",
			req: svc.CreateRuleRequest{
				ProjectID: &projectID,
				Name:      "Test Rule",
				Path:      "/test/rule.md",
				Content:   "# Test Rule\nContent here",
				CreatedBy: userID,
			},
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr, fr, pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			rule, err := service.CreateRule(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateRule() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreateRule() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreateRule() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreateRule() unexpected error: %v", err)
					return
				}
				if rule == nil {
					t.Errorf("CreateRule() expected rule, got nil")
					return
				}
				if rule.Name != tt.req.Name {
					t.Errorf("CreateRule() rule.Name = %v, want %v", rule.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestRuleService_GetRuleByID(t *testing.T) {
	ruleID := uuid.New()
	accountID := uuid.New()

	tests := []struct {
		name    string
		ruleID  uuid.UUID
		setup   func(*mocks.MockRuleRepository)
		wantErr bool
	}{
		{
			name:   "get existing rule",
			ruleID: ruleID,
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:   "fail when rule not found",
			ruleID: uuid.New(),
			setup: func(rr *mocks.MockRuleRepository) {
				// Rule not in mock
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			rule, err := service.GetRuleByID(ctx, tt.ruleID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetRuleByID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetRuleByID() unexpected error: %v", err)
					return
				}
				if rule == nil {
					t.Errorf("GetRuleByID() expected rule, got nil")
				}
			}
		})
	}
}

func TestRuleService_ListRules(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	ruleID := uuid.New()

	tests := []struct {
		name      string
		accountID *uuid.UUID
		projectID *uuid.UUID
		folderID  *uuid.UUID
		setup     func(*mocks.MockRuleRepository)
		wantErr   bool
	}{
		{
			name:      "list rules by account ID",
			accountID: &accountID,
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "list rules by project ID",
			projectID: &projectID,
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:     "list rules by folder ID",
			folderID: &folderID,
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					FolderID:  &folderID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name: "fail when no ID provided",
			setup: func(rr *mocks.MockRuleRepository) {
				// No setup needed
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			rules, err := service.ListRules(ctx, tt.accountID, tt.projectID, tt.folderID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ListRules() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("ListRules() unexpected error: %v", err)
					return
				}
				if rules == nil {
					t.Errorf("ListRules() expected rules, got nil")
				}
			}
		})
	}
}

func TestRuleService_UpdateRule(t *testing.T) {
	ruleID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()
	newName := "Updated Rule"
	newPath := "/updated/rule.md"
	newContent := "# Updated Rule\nNew content"

	tests := []struct {
		name    string
		ruleID  uuid.UUID
		req     svc.UpdateRuleRequest
		setup   func(*mocks.MockRuleRepository)
		wantErr bool
	}{
		{
			name:   "update rule name",
			ruleID: ruleID,
			req: svc.UpdateRuleRequest{
				Name: &newName,
			},
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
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
			name:   "update rule path",
			ruleID: ruleID,
			req: svc.UpdateRuleRequest{
				Path: &newPath,
			},
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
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
			name:   "update rule content",
			ruleID: ruleID,
			req: svc.UpdateRuleRequest{
				Content: &newContent,
			},
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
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
			name:   "fail when rule not found",
			ruleID: uuid.New(),
			req: svc.UpdateRuleRequest{
				Name: &newName,
			},
			setup: func(rr *mocks.MockRuleRepository) {
				// Rule not in mock
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			rule, err := service.UpdateRule(ctx, tt.ruleID, userID, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateRule() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("UpdateRule() unexpected error: %v", err)
					return
				}
				if rule == nil {
					t.Errorf("UpdateRule() expected rule, got nil")
					return
				}
				if tt.req.Name != nil && rule.Name != *tt.req.Name {
					t.Errorf("UpdateRule() rule.Name = %v, want %v", rule.Name, *tt.req.Name)
				}
			}
		})
	}
}

func TestRuleService_DeleteRule(t *testing.T) {
	ruleID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name    string
		ruleID  uuid.UUID
		setup   func(*mocks.MockRuleRepository)
		wantErr bool
	}{
		{
			name:   "delete existing rule",
			ruleID: ruleID,
			setup: func(rr *mocks.MockRuleRepository) {
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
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
			name:   "fail when rule not found",
			ruleID: uuid.New(),
			setup: func(rr *mocks.MockRuleRepository) {
				// Rule not in mock
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			err := service.DeleteRule(ctx, tt.ruleID, userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteRule() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("DeleteRule() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestRuleService_ListRulesWithAccessCheck(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	ruleID := uuid.New()

	tests := []struct {
		name      string
		accountID *uuid.UUID
		projectID *uuid.UUID
		folderID  *uuid.UUID
		setup     func(*mocks.MockRuleRepository, *mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr   bool
	}{
		{
			name:      "list rules by folder ID with access check",
			accountID: &accountID,
			folderID:  &folderID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					FolderID:  &folderID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "list rules by project ID with access check",
			accountID: &accountID,
			projectID: &projectID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				rr.Rules[ruleID] = &domain.Rule{
					ID:        ruleID,
					AccountID: accountID,
					ProjectID: &projectID,
					Name:      "Test Rule",
					Path:      "/test/rule.md",
					Content:   "# Test Rule",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "fail when account ID not provided",
			accountID: nil,
			folderID:  &folderID,
			setup: func(rr *mocks.MockRuleRepository, fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// No setup needed
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := mocks.NewMockRuleRepository()
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()

			tt.setup(rr, fr, pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewRuleService(rr, fr, pr, auditService)
			ctx := context.Background()

			rules, err := service.ListRulesWithAccessCheck(ctx, tt.accountID, tt.projectID, tt.folderID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ListRulesWithAccessCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("ListRulesWithAccessCheck() unexpected error: %v", err)
					return
				}
				if rules == nil {
					t.Errorf("ListRulesWithAccessCheck() expected rules, got nil")
				}
			}
		})
	}
}
