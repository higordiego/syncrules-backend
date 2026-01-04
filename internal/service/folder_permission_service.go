package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// FolderPermissionService handles folder permission business logic
type FolderPermissionService struct {
	permissionRepo repository.FolderPermissionRepository
	folderRepo     repository.FolderRepository
	projectRepo    repository.ProjectRepository
	userRepo       repository.UserRepository
	groupRepo      repository.GroupRepository
}

// NewFolderPermissionService creates a new folder permission service
func NewFolderPermissionService(
	permissionRepo repository.FolderPermissionRepository,
	folderRepo repository.FolderRepository,
	projectRepo repository.ProjectRepository,
	userRepo repository.UserRepository,
	groupRepo repository.GroupRepository,
) *FolderPermissionService {
	return &FolderPermissionService{
		permissionRepo: permissionRepo,
		folderRepo:     folderRepo,
		projectRepo:    projectRepo,
		userRepo:       userRepo,
		groupRepo:      groupRepo,
	}
}

// GetPermissionsWithAccessCheck gets permissions with account access validation
func (s *FolderPermissionService) GetPermissionsWithAccessCheck(ctx context.Context, folderID uuid.UUID, accountID uuid.UUID) ([]*domain.FolderPermission, error) {
	// Validate folder belongs to account
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// Check if folder belongs directly to account
	if folder.AccountID != nil && *folder.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
	}

	// Check if folder belongs to project that belongs to account
	if folder.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
		}
		if project.AccountID != accountID {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
		}
	}

	return s.permissionRepo.GetByFolderID(ctx, folderID)
}

// CreatePermissionRequest represents a request to create a folder permission
type CreateFolderPermissionRequest struct {
	FolderID       uuid.UUID
	TargetType     domain.PermissionTargetType
	TargetID       uuid.UUID
	PermissionType domain.PermissionType
	GrantedBy      uuid.UUID
}

// CreatePermission creates a new folder permission
func (s *FolderPermissionService) CreatePermission(ctx context.Context, req CreateFolderPermissionRequest) (*domain.FolderPermission, error) {
	// Validate permission type
	if !req.PermissionType.IsValid() {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Invalid permission type")
	}

	// Verify folder exists
	_, err := s.folderRepo.GetByID(ctx, req.FolderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// Verify target exists
	if req.TargetType == domain.PermissionTargetUser {
		_, err := s.userRepo.GetByID(ctx, req.TargetID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "User not found").WithError(err)
		}
	} else if req.TargetType == domain.PermissionTargetGroup {
		_, err := s.groupRepo.GetByID(ctx, req.TargetID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
		}
	} else {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Invalid target type")
	}

	// Check if permission already exists
	existing, err := s.permissionRepo.GetByFolderIDAndTarget(ctx, req.FolderID, req.TargetType, req.TargetID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check existing permission").WithError(err)
	}
	if existing != nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Permission already exists for this target")
	}

	permission := &domain.FolderPermission{
		ID:             uuid.New(),
		FolderID:       req.FolderID,
		TargetType:     req.TargetType,
		TargetID:       req.TargetID,
		PermissionType: req.PermissionType,
		GrantedBy:      req.GrantedBy,
		GrantedAt:      time.Now(),
	}

	if err := s.permissionRepo.Create(ctx, permission); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create permission").WithError(err)
	}

	return permission, nil
}

// CreatePermissionWithAccessCheck creates a permission with account access validation
func (s *FolderPermissionService) CreatePermissionWithAccessCheck(ctx context.Context, req CreateFolderPermissionRequest, accountID uuid.UUID) (*domain.FolderPermission, error) {
	// Validate folder belongs to account
	folder, err := s.folderRepo.GetByID(ctx, req.FolderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// Check if folder belongs directly to account
	if folder.AccountID != nil && *folder.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
	}

	// Check if folder belongs to project that belongs to account
	if folder.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
		}
		if project.AccountID != accountID {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
		}
	}

	// Use existing CreatePermission method
	return s.CreatePermission(ctx, req)
}

// DeletePermissionWithAccessCheck deletes a permission with account access validation
func (s *FolderPermissionService) DeletePermissionWithAccessCheck(ctx context.Context, id uuid.UUID, accountID uuid.UUID) error {
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Permission not found").WithError(err)
	}

	// Validate folder belongs to account
	folder, err := s.folderRepo.GetByID(ctx, permission.FolderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found")
	}

	// Check if folder belongs directly to account
	if folder.AccountID != nil && *folder.AccountID != accountID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
	}

	// Check if folder belongs to project that belongs to account
	if folder.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
		}
		if project.AccountID != accountID {
			return domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
		}
	}

	if err := s.permissionRepo.Delete(ctx, id); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete permission").WithError(err)
	}

	return nil
}

// UpdatePermissionWithAccessCheck updates a permission with account access validation
func (s *FolderPermissionService) UpdatePermissionWithAccessCheck(ctx context.Context, id uuid.UUID, permissionType domain.PermissionType, accountID uuid.UUID) (*domain.FolderPermission, error) {
	if !permissionType.IsValid() {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Invalid permission type")
	}

	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Permission not found").WithError(err)
	}

	// Validate folder belongs to account
	folder, err := s.folderRepo.GetByID(ctx, permission.FolderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found")
	}

	// Check if folder belongs directly to account
	if folder.AccountID != nil && *folder.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
	}

	// Check if folder belongs to project that belongs to account
	if folder.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
		}
		if project.AccountID != accountID {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
		}
	}

	permission.PermissionType = permissionType
	if err := s.permissionRepo.Update(ctx, permission); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update permission").WithError(err)
	}

	return permission, nil
}
