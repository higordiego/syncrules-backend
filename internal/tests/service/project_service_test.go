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

func TestProjectService_CreateProject(t *testing.T) {
	accountID := uuid.New()
	userID := uuid.New()
	desc := "Test Description"

	tests := []struct {
		name    string
		req     svc.CreateProjectRequest
		setup   func(*mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create project successfully",
			req: svc.CreateProjectRequest{
				AccountID:   accountID,
				Name:        "Test Project",
				Description: &desc,
				CreatedBy:   userID,
			},
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				ar.Accounts[accountID] = &domain.Account{
					ID:        accountID,
					Name:      "Test Account",
					Slug:      "test-account",
					CreatedBy: userID,
					Plan:      domain.PlanFreemium,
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
			name: "fail when name is empty",
			req: svc.CreateProjectRequest{
				AccountID:   accountID,
				Name:        "",
				Description: nil,
				CreatedBy:   userID,
			},
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				ar.Accounts[accountID] = &domain.Account{
					ID:        accountID,
					Name:      "Test Account",
					Slug:      "test-account",
					CreatedBy: userID,
					Plan:      domain.PlanFreemium,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when account not found",
			req: svc.CreateProjectRequest{
				AccountID:   uuid.New(),
				Name:        "Test Project",
				Description: nil,
				CreatedBy:   userID,
			},
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// Account not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail when user is not member",
			req: svc.CreateProjectRequest{
				AccountID:   accountID,
				Name:        "Test Project",
				Description: nil,
				CreatedBy:   uuid.New(),
			},
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				ar.Accounts[accountID] = &domain.Account{
					ID:        accountID,
					Name:      "Test Account",
					Slug:      "test-account",
					CreatedBy: userID,
					Plan:      domain.PlanFreemium,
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

			tt.setup(pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			project, err := service.CreateProject(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateProject() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreateProject() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreateProject() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreateProject() unexpected error: %v", err)
					return
				}
				if project == nil {
					t.Errorf("CreateProject() expected project, got nil")
					return
				}
				if project.Name != tt.req.Name {
					t.Errorf("CreateProject() project.Name = %v, want %v", project.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestProjectService_GetProjectByID(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		setup     func(*mocks.MockProjectRepository)
		wantErr   bool
	}{
		{
			name:      "get existing project",
			projectID: projectID,
			setup: func(pr *mocks.MockProjectRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "fail when project not found",
			projectID: uuid.New(),
			setup: func(pr *mocks.MockProjectRepository) {
				// Project not in mock
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			project, err := service.GetProjectByID(ctx, tt.projectID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetProjectByID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetProjectByID() unexpected error: %v", err)
					return
				}
				if project == nil {
					t.Errorf("GetProjectByID() expected project, got nil")
				}
			}
		})
	}
}

func TestProjectService_GetProjectByIDWithAccessCheck(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		userID    uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr   bool
	}{
		{
			name:      "get project with correct account and user",
			projectID: projectID,
			userID:    userID,
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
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
			name:      "fail when project belongs to different account",
			projectID: projectID,
			userID:    userID,
			accountID: uuid.New(),
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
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
		},
		{
			name:      "fail when user is not member",
			projectID: projectID,
			userID:    uuid.New(),
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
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
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			project, err := service.GetProjectByIDWithAccessCheck(ctx, tt.projectID, tt.userID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetProjectByIDWithAccessCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetProjectByIDWithAccessCheck() unexpected error: %v", err)
					return
				}
				if project == nil {
					t.Errorf("GetProjectByIDWithAccessCheck() expected project, got nil")
				}
			}
		})
	}
}

func TestProjectService_GetProjectsByAccountID(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()

	tests := []struct {
		name      string
		accountID uuid.UUID
		setup     func(*mocks.MockProjectRepository)
		wantErr   bool
	}{
		{
			name:      "get projects for account",
			accountID: accountID,
			setup: func(pr *mocks.MockProjectRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			projects, err := service.GetProjectsByAccountID(ctx, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetProjectsByAccountID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetProjectsByAccountID() unexpected error: %v", err)
					return
				}
				if projects == nil {
					t.Errorf("GetProjectsByAccountID() expected projects, got nil")
				}
			}
		})
	}
}

func TestProjectService_GetProjectsByAccountIDWithAccessCheck(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		accountID uuid.UUID
		userID    uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr   bool
	}{
		{
			name:      "get projects with correct account and user",
			accountID: accountID,
			userID:    userID,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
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
			name:      "fail when user is not member",
			accountID: accountID,
			userID:    uuid.New(),
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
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
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			fr := mocks.NewMockFolderRepository()
			ppr := mocks.NewMockProjectPermissionRepository()

			tt.setup(pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewProjectService(pr, ar, fr, ppr, auditService)
			ctx := context.Background()

			projects, err := service.GetProjectsByAccountIDWithAccessCheck(ctx, tt.accountID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetProjectsByAccountIDWithAccessCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetProjectsByAccountIDWithAccessCheck() unexpected error: %v", err)
					return
				}
				if projects == nil {
					t.Errorf("GetProjectsByAccountIDWithAccessCheck() expected projects, got nil")
				}
			}
		})
	}
}

func TestProjectService_UpdateProject(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()
	newName := "Updated Project"
	newDesc := "Updated Description"

	tests := []struct {
		name       string
		projectID  uuid.UUID
		userID     uuid.UUID
		updateName *string
		updateDesc *string
		setup      func(*mocks.MockProjectRepository, *mocks.MockAccountRepository, *mocks.MockProjectPermissionRepository)
		wantErr    bool
	}{
		{
			name:       "update project name",
			projectID:  projectID,
			userID:     userID,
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
			name:       "update project description",
			projectID:  projectID,
			userID:     userID,
			updateName: nil,
			updateDesc: &newDesc,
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
			updateName: &newName,
			updateDesc: nil,
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				// Project not in mock
			},
			wantErr: true,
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

			project, err := service.UpdateProject(ctx, tt.projectID, tt.userID, tt.updateName, tt.updateDesc)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateProject() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("UpdateProject() unexpected error: %v", err)
					return
				}
				if project == nil {
					t.Errorf("UpdateProject() expected project, got nil")
					return
				}
				if tt.updateName != nil && project.Name != *tt.updateName {
					t.Errorf("UpdateProject() project.Name = %v, want %v", project.Name, *tt.updateName)
				}
			}
		})
	}
}

func TestProjectService_DeleteProject(t *testing.T) {
	projectID := uuid.New()
	accountID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		userID    uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockAccountRepository, *mocks.MockProjectPermissionRepository)
		wantErr   bool
	}{
		{
			name:      "delete project successfully",
			projectID: projectID,
			userID:    userID,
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
			setup: func(pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository, ppr *mocks.MockProjectPermissionRepository) {
				// Project not in mock
			},
			wantErr: true,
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

			err := service.DeleteProject(ctx, tt.projectID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteProject() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("DeleteProject() unexpected error: %v", err)
				}
			}
		})
	}
}
