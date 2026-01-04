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

func TestProjectService_UpdateProjectWithAccessCheck(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()
	newName := "Updated Project"

	tests := []struct {
		name       string
		projectID  uuid.UUID
		userID     uuid.UUID
		accountID  uuid.UUID
		updateName *string
		updateDesc *string
		setup      func(*mocks.MockProjectRepository, *mocks.MockAccountRepository, *mocks.MockProjectPermissionRepository)
		wantErr    bool
		errCode    domain.ErrorCode
	}{
		{
			name:       "update project with access check successfully",
			projectID:  projectID,
			userID:     userID,
			accountID:  accountID,
			updateName: &newName,
			updateDesc: nil,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:       "fail when project not found",
			projectID:  uuid.New(),
			userID:     userID,
			accountID:  accountID,
			updateName: &newName,
			updateDesc: nil,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:       "fail when project belongs to different account",
			projectID:  projectID,
			userID:     userID,
			accountID:  uuid.New(),
			updateName: &newName,
			updateDesc: nil,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				otherAccountID := uuid.New()
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: otherAccountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:       "fail when user is not member",
			projectID:  projectID,
			userID:     uuid.New(),
			accountID:  accountID,
			updateName: &newName,
			updateDesc: nil,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// No member
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr, ar, ppr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			project, err := service.UpdateProjectWithAccessCheck(ctx, tt.projectID, tt.userID, tt.accountID, tt.updateName, tt.updateDesc)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateProjectWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("UpdateProjectWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("UpdateProjectWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("UpdateProjectWithAccessCheck() unexpected error: %v", err)
					return
				}
				if project == nil {
					t.Errorf("UpdateProjectWithAccessCheck() expected project, got nil")
					return
				}
				if tt.updateName != nil && project.Name != *tt.updateName {
					t.Errorf("UpdateProjectWithAccessCheck() project.Name = %v, want %v", project.Name, *tt.updateName)
				}
			}
		})
	}
}

func TestProjectService_DeleteProjectWithAccessCheck(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		userID    uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockAccountRepository, *mocks.MockProjectPermissionRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "delete project with access check successfully",
			projectID: projectID,
			userID:    userID,
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "fail when project not found",
			projectID: uuid.New(),
			userID:    userID,
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:      "fail when project belongs to different account",
			projectID: projectID,
			userID:    userID,
			accountID: uuid.New(),
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				otherAccountID := uuid.New()
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: otherAccountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:      "fail when user is not member",
			projectID: projectID,
			userID:    uuid.New(),
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// No member
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr, ar, ppr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			err := service.DeleteProjectWithAccessCheck(ctx, tt.projectID, tt.userID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteProjectWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("DeleteProjectWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("DeleteProjectWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("DeleteProjectWithAccessCheck() unexpected error: %v", err)
				}
			}
		})
	}
}
