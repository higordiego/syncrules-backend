package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// RuleService handles rule business logic
type RuleService struct {
	ruleRepo    repository.RuleRepository
	folderRepo  repository.FolderRepository
	projectRepo repository.ProjectRepository
}

// NewRuleService creates a new rule service
func NewRuleService(ruleRepo repository.RuleRepository, folderRepo repository.FolderRepository, projectRepo repository.ProjectRepository) *RuleService {
	return &RuleService{
		ruleRepo:    ruleRepo,
		folderRepo:  folderRepo,
		projectRepo: projectRepo,
	}
}

// CreateRuleRequest represents a request to create a rule
type CreateRuleRequest struct {
	AccountID *uuid.UUID `json:"accountId,omitempty"`
	ProjectID *uuid.UUID `json:"projectId,omitempty"`
	FolderID  *uuid.UUID `json:"folderId,omitempty"` // nil if root level
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Content   string     `json:"content"`
	CreatedBy uuid.UUID
}

// CreateRule creates a new rule
func (s *RuleService) CreateRule(ctx context.Context, req CreateRuleRequest) (*domain.Rule, error) {
	// Validate nil pointers
	if s.ruleRepo == nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Rule repository not initialized")
	}
	if s.folderRepo == nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Folder repository not initialized")
	}

	// Basic validation
	if strings.TrimSpace(req.Name) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Rule name is required")
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Rule path is required")
	}
	if strings.TrimSpace(req.Content) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Rule content is required")
	}
	if req.AccountID == nil && req.ProjectID == nil && req.FolderID == nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Rule must belong to an account, project, or folder")
	}
	// Removed check for both AccountID and ProjectID to allow context injection

	// Determine final AccountID and ProjectID based on folder and project
	var finalAccountID uuid.UUID
	var finalProjectID *uuid.UUID

	// Priority: folderId > projectId > accountId
	if req.FolderID != nil {
		// Get folder to determine its scope
		folder, err := s.folderRepo.GetByID(ctx, *req.FolderID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
		}

		// If folder belongs to a project, rule belongs to that project
		if folder.ProjectID != nil {
			finalProjectID = folder.ProjectID
			// Get project to get accountID
			project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
			if err != nil {
				return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
			}
			// Validate project belongs to account from context (if provided)
			if req.AccountID != nil && project.AccountID != *req.AccountID {
				return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
			}
			finalAccountID = project.AccountID
		} else if folder.AccountID != nil {
			// If folder is account-level, it's a Shared Folder
			// If request comes with ProjectID, it's a project trying to write to a shared folder
			if req.ProjectID != nil {
				return nil, domain.NewAppError(domain.ErrCodeForbidden, "Cannot create rules in shared folders. Shared folders are read-only in project context.")
			}

			// If folder is account-level, rule belongs to account
			// Validate folder belongs to account from context (if provided)
			if req.AccountID != nil && *folder.AccountID != *req.AccountID {
				return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
			}
			finalAccountID = *folder.AccountID
			finalProjectID = nil
		} else {
			// Fallback to context accountID
			if req.AccountID == nil {
				return nil, domain.NewAppError(domain.ErrCodeValidation, "Cannot determine account for rule")
			}
			finalAccountID = *req.AccountID
			finalProjectID = nil
		}
	} else if req.ProjectID != nil {
		// If projectId is provided but no folderId, rule belongs to project
		project, err := s.projectRepo.GetByID(ctx, *req.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
		}
		// Validate project belongs to account from context (if provided)
		if req.AccountID != nil && project.AccountID != *req.AccountID {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
		}
		finalAccountID = project.AccountID
		finalProjectID = req.ProjectID
	} else if req.AccountID != nil {
		// No projectId or folderId - rule belongs to account
		finalAccountID = *req.AccountID
		finalProjectID = nil
	} else {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Rule must belong to an account or a project")
	}

	rule := &domain.Rule{
		ID:        uuid.New(),
		AccountID: finalAccountID,
		ProjectID: finalProjectID,
		FolderID:  req.FolderID,
		Name:      strings.TrimSpace(req.Name),
		Path:      strings.TrimSpace(req.Path),
		Content:   req.Content,
		CreatedBy: req.CreatedBy,
	}

	if err := s.ruleRepo.Create(ctx, rule); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create rule").WithError(err)
	}

	return rule, nil
}

// ListRules lists rules by account, project, or folder ID
func (s *RuleService) ListRules(ctx context.Context, accountID, projectID, folderID *uuid.UUID) ([]*domain.Rule, error) {
	if folderID != nil {
		return s.ruleRepo.GetByFolderID(ctx, *folderID)
	}
	if projectID != nil {
		return s.ruleRepo.GetByProjectID(ctx, *projectID)
	}
	if accountID != nil {
		return s.ruleRepo.GetByAccountID(ctx, *accountID)
	}
	return nil, domain.NewAppError(domain.ErrCodeValidation, "Either accountID, projectID, or folderID must be provided")
}

// ListRulesWithAccessCheck lists rules with account access validation
func (s *RuleService) ListRulesWithAccessCheck(ctx context.Context, accountID, projectID, folderID *uuid.UUID) ([]*domain.Rule, error) {
	if accountID == nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Account ID is required")
	}

	if folderID != nil {
		// Validate folder belongs to account
		folder, err := s.folderRepo.GetByID(ctx, *folderID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
		}
		// For Account-level folders (no projectID), check accountID matches
		if folder.ProjectID == nil {
			if folder.AccountID == nil {
				return nil, domain.NewAppError(domain.ErrCodeValidation, "Account-level folder must have accountID")
			}
			if *folder.AccountID != *accountID {
				return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
			}
		} else {
			// For project-level folders, validate project belongs to account
			project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
			if err != nil {
				return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
			}
			if project.AccountID != *accountID {
				return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
			}
		}
		return s.ruleRepo.GetByFolderID(ctx, *folderID)
	}
	if projectID != nil {
		// Validate project belongs to account
		project, err := s.projectRepo.GetByID(ctx, *projectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
		}
		if project.AccountID != *accountID {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
		}
		return s.ruleRepo.GetByProjectID(ctx, *projectID)
	}
	// List account-level rules
	return s.ruleRepo.GetByAccountID(ctx, *accountID)
}

// GetRuleByID gets a rule by ID
func (s *RuleService) GetRuleByID(ctx context.Context, ruleID uuid.UUID) (*domain.Rule, error) {
	rule, err := s.ruleRepo.GetByID(ctx, ruleID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Rule not found").WithError(err)
	}
	return rule, nil
}

// UpdateRuleRequest represents a request to update a rule
type UpdateRuleRequest struct {
	Name    *string `json:"name,omitempty"`
	Path    *string `json:"path,omitempty"`
	Content *string `json:"content,omitempty"`
}

// UpdateRule updates a rule
func (s *RuleService) UpdateRule(ctx context.Context, ruleID uuid.UUID, userID uuid.UUID, req UpdateRuleRequest) (*domain.Rule, error) {
	rule, err := s.ruleRepo.GetByID(ctx, ruleID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Rule not found").WithError(err)
	}

	// Check if rule belongs to a shared folder (Read-Only)
	if rule.FolderID != nil {
		folder, err := s.folderRepo.GetByID(ctx, *rule.FolderID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
		}
		// If folder is Account-level (no ProjectID) it is a Shared Folder
		if folder.ProjectID == nil && folder.AccountID != nil {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Cannot edit rules in shared folders. Shared folders are read-only.")
		}
	}

	if req.Name != nil {
		rule.Name = strings.TrimSpace(*req.Name)
	}
	if req.Path != nil {
		rule.Path = strings.TrimSpace(*req.Path)
	}
	if req.Content != nil {
		rule.Content = *req.Content
	}

	if err := s.ruleRepo.Update(ctx, rule); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update rule").WithError(err)
	}

	return rule, nil
}

// DeleteRule deletes a rule
func (s *RuleService) DeleteRule(ctx context.Context, ruleID uuid.UUID, userID uuid.UUID) error {
	rule, err := s.ruleRepo.GetByID(ctx, ruleID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Rule not found").WithError(err)
	}

	// Check if rule belongs to a shared folder (Read-Only)
	if rule.FolderID != nil {
		folder, err := s.folderRepo.GetByID(ctx, *rule.FolderID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
		}
		// If folder is Account-level (no ProjectID) it is a Shared Folder
		if folder.ProjectID == nil && folder.AccountID != nil {
			return domain.NewAppError(domain.ErrCodeForbidden, "Cannot delete rules in shared folders. Shared folders are read-only.")
		}
	}

	if err := s.ruleRepo.Delete(ctx, ruleID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete rule").WithError(err)
	}

	return nil
}

// MoveRuleRequest represents a request to move a rule
type MoveRuleRequest struct {
	FolderID     uuid.UUID `json:"folderId"`
	DisplayOrder int       `json:"displayOrder"`
}

// MoveRule moves a rule to a new folder and updates its display order
func (s *RuleService) MoveRule(ctx context.Context, ruleID uuid.UUID, newFolderID *uuid.UUID, newDisplayOrder int, userID uuid.UUID) error {
	// 1. Get rule
	rule, err := s.ruleRepo.GetByID(ctx, ruleID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Rule not found").WithError(err)
	}

	// 2. Verify new folder exists (if not root)
	var newFolder *domain.Folder
	if newFolderID != nil {
		f, err := s.folderRepo.GetByID(ctx, *newFolderID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Target folder not found").WithError(err)
		}
		newFolder = f

		// Check if target folder is a shared folder (account-level folder shared with project)
		// Shared folders have accountId but projectId is null when viewed in a project
		if newFolder.AccountID != nil && newFolder.ProjectID == nil {
			isShared, err := s.folderRepo.IsSharedWithAnyProject(ctx, *newFolderID)
			if err != nil {
				return domain.NewAppError(domain.ErrCodeInternal, "Failed to check folder sharing status").WithError(err)
			}
			if isShared {
				return domain.NewAppError(domain.ErrCodeValidation, "Cannot move rule into a shared folder. Shared folders are read-only.")
			}
		}

		// 3. Validate that rule and folder belong to the same scope (account vs project)
		if rule.ProjectID == nil && newFolder.ProjectID != nil {
			return domain.NewAppError(domain.ErrCodeValidation, "Cannot move account-level rule to project-level folder")
		}
		if rule.ProjectID != nil && newFolder.ProjectID == nil {
			return domain.NewAppError(domain.ErrCodeValidation, "Cannot move project-level rule to account-level folder")
		}

		// Validate AccountID match
		if newFolder.AccountID != nil && rule.AccountID != *newFolder.AccountID {
			return domain.NewAppError(domain.ErrCodeValidation, "Rule and folder must belong to the same account")
		}

		if rule.ProjectID != nil && newFolder.ProjectID != nil && *rule.ProjectID != *newFolder.ProjectID {
			return domain.NewAppError(domain.ErrCodeValidation, "Rule and folder must belong to the same project")
		}
	}

	// 4. Get all rules in the target location to calculate display order
	var targetFolderRules []*domain.Rule
	if newFolderID != nil {
		targetFolderRules, err = s.ruleRepo.GetByFolderID(ctx, *newFolderID)
	} else {
		// Root level rules
		if rule.ProjectID != nil {
			targetFolderRules, err = s.ruleRepo.GetByProjectID(ctx, *rule.ProjectID)
			// Filter for only root rules (this returns all rules in project, so we need to filter)
			// Ideally repo should have GetByProjectIDAndRoot or similar, but for now we filter in memory
			var rootRules []*domain.Rule
			for _, r := range targetFolderRules {
				if r.FolderID == nil {
					rootRules = append(rootRules, r)
				}
			}
			targetFolderRules = rootRules
		} else if rule.AccountID != uuid.Nil {
			targetFolderRules, err = s.ruleRepo.GetByAccountID(ctx, rule.AccountID)
			// Filter for root rules
			var rootRules []*domain.Rule
			for _, r := range targetFolderRules {
				if r.FolderID == nil {
					rootRules = append(rootRules, r)
				}
			}
			targetFolderRules = rootRules
		}
	}

	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to get rules in target location").WithError(err)
	}

	// Filter out the rule being moved if it's currently in this location
	var siblings []*domain.Rule
	for _, r := range targetFolderRules {
		if r.ID != ruleID {
			siblings = append(siblings, r)
		}
	}

	// Clamp display order
	if newDisplayOrder < 0 {
		newDisplayOrder = 0
	}
	if newDisplayOrder > len(siblings) {
		newDisplayOrder = len(siblings)
	}

	// 5. Move the rule
	if err := s.ruleRepo.MoveRule(ctx, ruleID, newFolderID, newDisplayOrder); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to move rule").WithError(err)
	}

	return nil
}
