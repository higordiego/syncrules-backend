package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// ProjectPermissionService handles project permission business logic
type ProjectPermissionService struct {
	permissionRepo repository.ProjectPermissionRepository
	projectRepo    repository.ProjectRepository
	accountRepo    repository.AccountRepository
}

// NewProjectPermissionService creates a new project permission service
func NewProjectPermissionService(permissionRepo repository.ProjectPermissionRepository, projectRepo repository.ProjectRepository, accountRepo repository.AccountRepository) *ProjectPermissionService {
	return &ProjectPermissionService{
		permissionRepo: permissionRepo,
		projectRepo:    projectRepo,
		accountRepo:    accountRepo,
	}
}

// CreatePermissionRequest represents a request to create a permission
type CreatePermissionRequest struct {
	ProjectID      uuid.UUID                   `json:"projectId"`
	TargetType     domain.PermissionTargetType `json:"targetType"`
	TargetID       uuid.UUID                   `json:"targetId"`
	PermissionType domain.PermissionType       `json:"permissionType"`
	GrantedBy      uuid.UUID
}

// CreatePermission creates a new project permission
func (s *ProjectPermissionService) CreatePermission(ctx context.Context, req CreatePermissionRequest) (*domain.ProjectPermission, error) {
	// Validate nil pointers
	if s.projectRepo == nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Project repository not initialized")
	}
	if s.permissionRepo == nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Permission repository not initialized")
	}
	if s.accountRepo == nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Account repository not initialized")
	}

	// Verify project exists
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Check if permission already exists
	existing, _ := s.permissionRepo.GetByProjectIDAndTarget(ctx, req.ProjectID, req.TargetType, req.TargetID)
	if existing != nil {
		// Se a permissão já existe, verificar se o usuário é owner da organização
		// Se for owner, atualizar a permissão existente ao invés de retornar erro
		member, err := s.accountRepo.GetMember(ctx, project.AccountID, req.GrantedBy)
		if err == nil && member != nil && member.Role == domain.AccountRoleOwner {
			// Owner pode atualizar permissões existentes
			existing.PermissionType = req.PermissionType
			existing.GrantedBy = req.GrantedBy
			if err := s.permissionRepo.Update(ctx, existing); err != nil {
				return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update permission").WithError(err)
			}
			return existing, nil
		}
		// Se não for owner, retornar erro como antes
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Permission already exists for this target")
	}

	permission := &domain.ProjectPermission{
		ID:             uuid.New(),
		ProjectID:      req.ProjectID,
		TargetType:     req.TargetType,
		TargetID:       req.TargetID,
		PermissionType: req.PermissionType,
		GrantedBy:      req.GrantedBy,
	}

	if err := s.permissionRepo.Create(ctx, permission); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create permission").WithError(err)
	}
	return permission, nil
}

// CreatePermissionWithAccessCheck creates a permission with account access validation
func (s *ProjectPermissionService) CreatePermissionWithAccessCheck(ctx context.Context, req CreatePermissionRequest, accountID uuid.UUID) (*domain.ProjectPermission, error) {
	// Validate project belongs to account
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	// Use existing CreatePermission method (it already validates project exists)
	return s.CreatePermission(ctx, req)
}

// ListPermissionsWithAccessCheck lists permissions with account access validation
func (s *ProjectPermissionService) ListPermissionsWithAccessCheck(ctx context.Context, projectID uuid.UUID, accountID uuid.UUID) ([]*domain.ProjectPermission, error) {
	// Validate project belongs to account
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	permissions, err := s.permissionRepo.GetByProjectID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get permissions").WithError(err)
	}
	return permissions, nil
}

// UpdatePermissionWithAccessCheck updates a permission with account access validation
func (s *ProjectPermissionService) UpdatePermissionWithAccessCheck(ctx context.Context, permissionID uuid.UUID, permissionType domain.PermissionType, accountID uuid.UUID) (*domain.ProjectPermission, error) {
	// Get permission to find project
	permission, err := s.permissionRepo.GetByID(ctx, permissionID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Permission not found").WithError(err)
	}

	// Validate project belongs to account
	project, err := s.projectRepo.GetByID(ctx, permission.ProjectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	permission.PermissionType = permissionType
	if err := s.permissionRepo.Update(ctx, permission); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update permission").WithError(err)
	}
	return permission, nil
}

// DeletePermissionWithAccessCheck deletes a permission with account access validation
func (s *ProjectPermissionService) DeletePermissionWithAccessCheck(ctx context.Context, permissionID uuid.UUID, accountID uuid.UUID) error {
	// Get permission to find project
	permission, err := s.permissionRepo.GetByID(ctx, permissionID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Permission not found").WithError(err)
	}

	// Validate project belongs to account
	project, err := s.projectRepo.GetByID(ctx, permission.ProjectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	if project.AccountID != accountID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	if err := s.permissionRepo.Delete(ctx, permissionID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete permission").WithError(err)
	}
	return nil
}

// ToggleInheritPermissionsRequest represents a request to toggle inherit permissions
type ToggleInheritPermissionsRequest struct {
	ProjectID uuid.UUID
	Enabled   bool
}

// ToggleInheritPermissionsWithAccessCheck toggles inherit permissions with account access validation
func (s *ProjectPermissionService) ToggleInheritPermissionsWithAccessCheck(ctx context.Context, req ToggleInheritPermissionsRequest, accountID uuid.UUID) (*domain.Project, error) {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate project belongs to account
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	// Update inherit permissions flag
	project.InheritPermissions = req.Enabled

	// Save project
	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update project inherit permissions").WithError(err)
	}

	return project, nil
}
