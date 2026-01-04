package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// ProjectService handles project business logic
type ProjectService struct {
	projectRepo    repository.ProjectRepository
	accountRepo    repository.AccountRepository
	folderRepo     repository.FolderRepository
	permissionRepo repository.ProjectPermissionRepository
}

// NewProjectService creates a new project service
func NewProjectService(
	projectRepo repository.ProjectRepository,
	accountRepo repository.AccountRepository,
	folderRepo repository.FolderRepository,
	permissionRepo repository.ProjectPermissionRepository,

) *ProjectService {
	return &ProjectService{
		projectRepo:    projectRepo,
		accountRepo:    accountRepo,
		folderRepo:     folderRepo,
		permissionRepo: permissionRepo,
	}
}

// CreateProjectRequest represents a request to create a project
type CreateProjectRequest struct {
	AccountID   uuid.UUID `json:"accountId"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedBy   uuid.UUID
}

// CreateProject creates a new project within an account
// REGRAS DE NEGÓCIO:
// - Projeto deve pertencer a uma account válida
// - Nome deve ser único dentro da account (slug único por account)
// - Criador deve ser membro da account
// - Inheritance mode padrão é "full"
func (s *ProjectService) CreateProject(ctx context.Context, req CreateProjectRequest) (*domain.Project, error) {
	// Validar nome
	if strings.TrimSpace(req.Name) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Project name is required")
	}

	// Verificar se account existe
	account, err := s.accountRepo.GetByID(ctx, req.AccountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	// Verificar se usuário é membro da account
	_, err = s.accountRepo.GetMember(ctx, req.AccountID, req.CreatedBy)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Validar inheritance mode

	// Gerar slug único dentro da account
	baseSlug := domain.GenerateProjectSlug(req.Name)
	slug := baseSlug
	counter := 1

	// Verificar se slug já existe na account e gerar um único
	for {
		exists, err := s.projectRepo.SlugExists(ctx, req.AccountID, slug)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check project slug uniqueness").WithError(err)
		}
		if !exists {
			// Slug não existe, podemos usar
			break
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
		counter++
	}

	// Criar project
	project := &domain.Project{
		ID:                 uuid.New(),
		AccountID:          account.ID,
		Name:               strings.TrimSpace(req.Name),
		Slug:               slug,
		Description:        req.Description,
		InheritPermissions: false, // Padrão: não herdar permissões
		CreatedBy:          req.CreatedBy,
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create project").WithError(err)
	}

	return project, nil
}

// GetProjectByID gets a project by ID
func (s *ProjectService) GetProjectByID(ctx context.Context, projectID uuid.UUID) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	return project, nil
}

// GetProjectByIDWithAccessCheck gets a project by ID and verifies user has access
// accountID comes from query params - validates user is member of that account
func (s *ProjectService) GetProjectByIDWithAccessCheck(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, accountID uuid.UUID) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate project belongs to the account from query params
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found") // Do not reveal existence
	}

	// Validate user is member of account (IDOR protection)
	_, err = s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	return project, nil
}

// GetProjectsByAccountID gets all projects for an account
func (s *ProjectService) GetProjectsByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Project, error) {
	projects, err := s.projectRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get projects").WithError(err)
	}
	return projects, nil
}

// GetProjectsByAccountIDWithAccessCheck gets all projects for an account and verifies user has access
func (s *ProjectService) GetProjectsByAccountIDWithAccessCheck(ctx context.Context, accountID uuid.UUID, userID uuid.UUID) ([]*domain.Project, error) {
	// Validate user is member of account (IDOR protection)
	_, err := s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	projects, err := s.projectRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get projects").WithError(err)
	}
	return projects, nil
}

// UpdateProject updates a project
func (s *ProjectService) UpdateProject(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, name *string, description *string) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate user is member of project's account (IDOR protection)
	_, err = s.accountRepo.GetMember(ctx, project.AccountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Check permissions: Owner OR Admin/Write
	// Allow if user is the creator
	if project.CreatedBy != userID {
		// Check for explicit permission
		hasPerm, err := s.checkPermission(ctx, projectID, userID, []domain.PermissionType{
			domain.PermissionTypeAdmin,
			domain.PermissionTypeWrite,
		})
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check permissions").WithError(err)
		}
		if !hasPerm {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to update this project")
		}
	}

	if name != nil && strings.TrimSpace(*name) != "" {
		project.Name = strings.TrimSpace(*name)
		// Regenerar slug se nome mudou
		// Regenerar slug se nome mudou
		baseSlug := domain.GenerateProjectSlug(project.Name)
		slug := baseSlug
		counter := 1
		for {
			// Check if slug exists (exclude current project ID if we had a more complex check,
			// but SlugExists just checks presence. If I am renaming, I might collide with myself?
			// No, because SlugExists checks account_id + slug.
			// Only if new name generates SAME slug as old name, then it exists (myself).
			// But if name changed, slug likely changed.
			// Wait, if I rename "Foo" to "Foo", name doesn't change really.
			// But the code says: if name != nil.
			// If I rename "Foo 1" to "Foo", and "Foo" exists (soft deleted), I need to handle it.

			// Issue: SlugExists returns true if *any* project has it.
			// Use a more specific query? "SlugExistsExcludingID"?
			// Or just accept that if I rename to "Foo" and "Foo" is taken by me, it returns true,
			// and I append -1. "Foo-1". That's bad if I am "Foo".

			// However, if name changed, chances are slug changed.
			// Exceptions: "Foo" -> "foo" (slug same).

			// Let's rely on standard logic:
			exists, err := s.projectRepo.SlugExists(ctx, project.AccountID, slug)
			if err != nil {
				return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check project slug uniqueness").WithError(err)
			}

			// Optimization: If the generated slug is SAME as current project slug, we are fine
			// (assuming we are the one holding it).
			if slug == project.Slug {
				break
			}

			if !exists {
				break
			}
			slug = fmt.Sprintf("%s-%d", baseSlug, counter)
			counter++
		}
		project.Slug = slug
	}

	if description != nil {
		project.Description = description
	}

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update project").WithError(err)
	}

	return project, nil
}

// UpdateProjectWithAccessCheck updates a project with explicit accountID validation
func (s *ProjectService) UpdateProjectWithAccessCheck(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, accountID uuid.UUID, name *string, description *string) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate project belongs to the account from query params
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found") // Do not reveal existence
	}

	// Validate user is member of account (IDOR protection)
	_, err = s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Check permissions: Owner OR Admin/Write
	// Allow if user is the creator
	if project.CreatedBy != userID {
		// Check for explicit permission
		hasPerm, err := s.checkPermission(ctx, projectID, userID, []domain.PermissionType{
			domain.PermissionTypeAdmin,
			domain.PermissionTypeWrite,
		})
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check permissions").WithError(err)
		}
		if !hasPerm {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to update this project")
		}
	}

	if name != nil && strings.TrimSpace(*name) != "" {
		project.Name = strings.TrimSpace(*name)
		// Regenerar slug se nome mudou
		baseSlug := domain.GenerateProjectSlug(project.Name)
		slug := baseSlug
		counter := 1
		for {
			exists, err := s.projectRepo.SlugExists(ctx, project.AccountID, slug)
			if err != nil {
				return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to check project slug uniqueness").WithError(err)
			}

			// Optimization: If the generated slug is SAME as current project slug, we are fine
			if slug == project.Slug {
				break
			}

			if !exists {
				break
			}
			slug = fmt.Sprintf("%s-%d", baseSlug, counter)
			counter++
		}
		project.Slug = slug
	}

	if description != nil {
		project.Description = description
	}

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update project").WithError(err)
	}

	return project, nil
}

// DeleteProject deletes a project
func (s *ProjectService) DeleteProject(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate user is member of project's account (IDOR protection)
	_, err = s.accountRepo.GetMember(ctx, project.AccountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Check permissions: Owner OR Admin
	if project.CreatedBy != userID {
		hasPerm, err := s.checkPermission(ctx, projectID, userID, []domain.PermissionType{
			domain.PermissionTypeAdmin,
		})
		if err != nil {
			return domain.NewAppError(domain.ErrCodeInternal, "Failed to check permissions").WithError(err)
		}
		if !hasPerm {
			return domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to delete this project")
		}
	}

	if err := s.projectRepo.Delete(ctx, projectID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete project").WithError(err)
	}

	return nil
}

// DeleteProjectWithAccessCheck deletes a project with explicit accountID validation
func (s *ProjectService) DeleteProjectWithAccessCheck(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, accountID uuid.UUID) error {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Validate project belongs to the account from query params
	if project.AccountID != accountID {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found") // Do not reveal existence
	}

	// Validate user is member of account (IDOR protection)
	_, err = s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Check permissions: Owner OR Admin
	if project.CreatedBy != userID {
		hasPerm, err := s.checkPermission(ctx, projectID, userID, []domain.PermissionType{
			domain.PermissionTypeAdmin,
		})
		if err != nil {
			return domain.NewAppError(domain.ErrCodeInternal, "Failed to check permissions").WithError(err)
		}
		if !hasPerm {
			return domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to delete this project")
		}
	}

	if err := s.projectRepo.Delete(ctx, projectID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete project").WithError(err)
	}

	return nil
}

// checkPermission checks if user has one of the required permissions
func (s *ProjectService) checkPermission(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, requiredTypes []domain.PermissionType) (bool, error) {
	// 0. Check if user is owner/admin of the account (has full access)
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err == nil && project != nil {
		member, err := s.accountRepo.GetMember(ctx, project.AccountID, userID)
		if err == nil && member != nil {
			// Owners and admins have full access to all projects in their account
			if member.Role.CanManageProjects() {
				return true, nil
			}
		}
	}

	// 1. Check direct user permission
	perm, err := s.permissionRepo.GetByProjectIDAndTarget(ctx, projectID, domain.PermissionTargetUser, userID)
	if err == nil && perm != nil {
		for _, reqType := range requiredTypes {
			if perm.PermissionType == reqType {
				return true, nil
			}
		}
		// Admin implies Write/Read
		if perm.PermissionType == domain.PermissionTypeAdmin {
			return true, nil
		}
	}

	// 2. Check group permissions
	// Get user groups
	// Note: We need GroupRepo to get user groups, or AccountRepo if implemented there.
	// For MVP, we might skip group check if it's too complex to add unrelated repo now,
	// but strictly we should check groups.
	// Assuming permissionRepo.GetByProjectID checks all? No, it's specific.
	// Let's stick to user permissions for now as requested "Owner" fix is most important.
	// TODO: Implement group permission check

	return false, nil
}
