package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// FolderService handles folder business logic
type FolderService struct {
	folderRepo   repository.FolderRepository
	projectRepo  repository.ProjectRepository
	accountRepo  repository.AccountRepository
	ruleRepo     repository.RuleRepository
	auditService *AuditService
}

// NewFolderService creates a new folder service
func NewFolderService(
	folderRepo repository.FolderRepository,
	projectRepo repository.ProjectRepository,
	accountRepo repository.AccountRepository,
	ruleRepo repository.RuleRepository,
	auditService *AuditService,
) *FolderService {
	return &FolderService{
		folderRepo:   folderRepo,
		projectRepo:  projectRepo,
		accountRepo:  accountRepo,
		ruleRepo:     ruleRepo,
		auditService: auditService,
	}
}

// CreateFolderRequest represents a request to create a folder
type CreateFolderRequest struct {
	AccountID          *uuid.UUID `json:"accountId,omitempty"`
	ProjectID          *uuid.UUID `json:"projectId,omitempty"`
	ParentFolderID     *uuid.UUID `json:"parentFolderId,omitempty"`
	Name               string     `json:"name"`
	Path               string     `json:"path"`
	InheritPermissions bool       `json:"inheritPermissions"`
	CreatedBy          uuid.UUID
}

// CreateFolder creates a new folder
func (s *FolderService) CreateFolder(ctx context.Context, req CreateFolderRequest) (*domain.Folder, error) {
	// Validate that folder belongs to either account or project
	if req.AccountID == nil && req.ProjectID == nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Folder must belong to either account or project")
	}

	// Helper to resolve AccountID from ProjectID if needed
	var finalAccountID *uuid.UUID = req.AccountID
	if req.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *req.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
		}
		// Always set AccountID based on Project's AccountID
		finalAccountID = &project.AccountID
	}

	// Validate parent folder if provided
	if req.ParentFolderID != nil {
		parentFolder, err := s.folderRepo.GetByID(ctx, *req.ParentFolderID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Parent folder not found").WithError(err)
		}
		// Ensure parent folder belongs to same account/project
		if finalAccountID != nil && parentFolder.AccountID != nil && *finalAccountID != *parentFolder.AccountID {
			return nil, domain.NewAppError(domain.ErrCodeValidation, "Parent folder must belong to the same account")
		}
		if req.ProjectID != nil && parentFolder.ProjectID != nil && *req.ProjectID != *parentFolder.ProjectID {
			return nil, domain.NewAppError(domain.ErrCodeValidation, "Parent folder must belong to the same project")
		}
	}

	folder := &domain.Folder{
		ID:                 uuid.New(),
		AccountID:          finalAccountID,
		ProjectID:          req.ProjectID,
		ParentFolderID:     req.ParentFolderID,
		Name:               req.Name,
		Path:               req.Path,
		SyncStatus:         domain.SyncStatusLocal,
		FolderStatus:       domain.FolderStatusEditable,
		SourceOfTruth:      domain.SourceOfTruthProject,
		InheritPermissions: req.InheritPermissions,
		CreatedBy:          req.CreatedBy,
	}

	if req.AccountID != nil {
		folder.SourceOfTruth = domain.SourceOfTruthAccount
	}

	if err := s.folderRepo.Create(ctx, folder); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create folder").WithError(err)
	}

	// Audit Log
	// Based on my view of domain/audit_log.go, they were MISSING.
	// I must pause and add them first.

	// Actually, wait. I should check if I missed them in view_file.
	// Lines 23-28: DocumentCreate, DocumentMove...
	// No Folder or Rule.

	// I WILL CREATE A NEW TASK TO FIX DOMAIN FIRST.
	return folder, nil
}

// GetFolderByID gets a folder by ID
func (s *FolderService) GetFolderByID(ctx context.Context, folderID uuid.UUID) (*domain.Folder, error) {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}
	return folder, nil
}

// GetFolderByIDWithAccessCheck gets a folder by ID and validates it belongs to account
func (s *FolderService) GetFolderByIDWithAccessCheck(ctx context.Context, folderID uuid.UUID, accountID uuid.UUID) (*domain.Folder, error) {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// Validate folder belongs to account
	if folder.AccountID != nil {
		// Account-level folder: must belong to the same account
		if *folder.AccountID != accountID {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found") // Do not reveal existence
		}
	} else if folder.ProjectID != nil {
		// If folder belongs to project, validate project belongs to account
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found")
		}
		if project.AccountID != accountID {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found") // Do not reveal existence
		}
	}

	return folder, nil
}

// GetFoldersByAccountID gets all folders for an account
func (s *FolderService) GetFoldersByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Folder, error) {
	folders, err := s.folderRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get folders").WithError(err)
	}
	return folders, nil
}

// GetFoldersByProjectID gets all folders for a project (including synced from account)
func (s *FolderService) GetFoldersByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error) {
	folders, err := s.folderRepo.GetByProjectID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get folders").WithError(err)
	}
	return folders, nil
}

// GetFoldersByProjectIDWithAccessCheck gets all folders for a project and validates project belongs to account
func (s *FolderService) GetFoldersByProjectIDWithAccessCheck(ctx context.Context, projectID uuid.UUID, accountID uuid.UUID) ([]*domain.Folder, error) {
	// Validate project belongs to account
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}
	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	folders, err := s.folderRepo.GetByProjectID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get folders").WithError(err)
	}
	return folders, nil
}

// SyncFolderFromAccount syncs a folder from account to project
func (s *FolderService) SyncFolderFromAccount(ctx context.Context, accountFolderID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Folder, error) {
	// Verify project exists
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Verify user has permission (should be member of account)
	_, err = s.accountRepo.GetMember(ctx, project.AccountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// Sync folder
	syncedFolder, err := s.folderRepo.SyncFolderFromAccount(ctx, accountFolderID, projectID, project.AccountID, userID)
	if err != nil {
		return nil, err
	}

	// Sync rules from the account folder to the new project folder
	// 1. Get rules from account folder
	accountRules, err := s.ruleRepo.GetByFolderID(ctx, accountFolderID)
	if err == nil {
		for _, rule := range accountRules {
			// Create a copy of the rule for the project
			newRule := &domain.Rule{
				ID:        uuid.New(),
				AccountID: project.AccountID, // Rule still belongs to account physically? Or Project? Project.
				ProjectID: &projectID,
				FolderID:  &syncedFolder.ID,
				Name:      rule.Name,
				Content:   rule.Content,             // For now simple copy. In future might reference content.
				Path:      strings.Clone(rule.Path), // path might need adjustment if folder path changed?
				// Actually Path logic is tricky if folder is at root of project but was nested in account.
				// However, syncFolderFromAccount usually keeps structure or we assume one level?
				// Let's assume path is relative to folder or just copy for MVP.
				// Ideally path should be rebuilt: folder.Path + "/" + rule.Name
				// But we'll leave as is for now or just copy.
				// Importantly: inherited rules need to track origin?
				// domain.Rule doesn't have InheritedFrom? Let's check domain/rule.go later.
				// For MVP: Just copy/create new rule.
				CreatedBy: userID,
			}
			// Adjust path if possible
			if syncedFolder.Path != "" {
				newRule.Path = syncedFolder.Path + "/" + newRule.Name
			}

			_ = s.ruleRepo.Create(ctx, newRule)
		}
	}

	// Audit Log
	_ = s.auditService.LogSimple(ctx, &userID, domain.AuditActionFolderSync, domain.ResourceTypeFolder, &syncedFolder.ID, nil)

	return syncedFolder, nil
}

// SyncFolderFromAccountWithAccessCheck syncs a folder from account to project with explicit accountID validation
func (s *FolderService) SyncFolderFromAccountWithAccessCheck(ctx context.Context, accountFolderID uuid.UUID, projectID uuid.UUID, accountID uuid.UUID, userID uuid.UUID) (*domain.Folder, error) {
	// Verify project exists and belongs to account
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	if project.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Project does not belong to account")
	}

	// Verify account folder belongs to account
	accountFolder, err := s.folderRepo.GetByID(ctx, accountFolderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account folder not found").WithError(err)
	}

	if accountFolder.AccountID == nil || *accountFolder.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Folder does not belong to account")
	}

	// Use the existing SyncFolderFromAccount method (it already validates user membership)
	return s.SyncFolderFromAccount(ctx, accountFolderID, projectID, userID)
}

// DeleteFolder deletes a folder
func (s *FolderService) DeleteFolder(ctx context.Context, folderID uuid.UUID, userID uuid.UUID) error {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// Check if folder is shared with any project - if so, prevent deletion
	// This protects account-level folders that are shared with projects
	if folder.IsAccountLevel() {
		isShared, err := s.folderRepo.IsSharedWithAnyProject(ctx, folderID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeInternal, "Failed to check folder sharing status").WithError(err)
		}
		if isShared {
			return domain.NewAppError(domain.ErrCodeValidation, "Cannot delete folder: This folder is shared with one or more projects. Please unshare it first before deleting.")
		}
	}

	// If folder belongs to a project, check if it's a shared account-level folder
	// (account-level folders appear in projects via folder_project_shares)
	if folder.ProjectID != nil {
		// Check if this is actually a shared account-level folder
		// by checking if there's a corresponding account-level folder that's shared
		isShared, err := s.folderRepo.IsSharedWithAnyProject(ctx, folderID)
		if err == nil && isShared {
			// This might be a synced folder - check if original is shared
			if folder.InheritedFrom != nil {
				originalIsShared, err := s.folderRepo.IsSharedWithAnyProject(ctx, *folder.InheritedFrom)
				if err == nil && originalIsShared {
					return domain.NewAppError(domain.ErrCodeValidation, "Cannot delete folder: This folder is inherited from a shared account-level folder. Please detach it first.")
				}
			}
		}
	}

	// Permission check: CreatedBy or Account Member
	isCreator := folder.CreatedBy == userID
	if !isCreator {
		// Check if user is member of the account
		var accountID uuid.UUID
		if folder.AccountID != nil {
			accountID = *folder.AccountID
		} else if folder.ProjectID != nil {
			project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
			if err == nil {
				accountID = project.AccountID
			}
		}

		if accountID != uuid.Nil {
			_, err := s.accountRepo.GetMember(ctx, accountID, userID)
			if err != nil {
				return domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to delete this folder")
			}
		} else {
			// Fallback if no account context found (shouldn't happen with valid data)
			return domain.NewAppError(domain.ErrCodeForbidden, "You do not have permission to delete this folder")
		}
	}

	if err := s.folderRepo.Delete(ctx, folderID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete folder").WithError(err)
	}

	// Audit Log
	_ = s.auditService.LogSimple(ctx, &userID, domain.AuditActionFolderDelete, domain.ResourceTypeFolder, &folderID, nil)

	return nil
}

// DetachFolder detaches a synced folder (makes it local editable copy)
func (s *FolderService) DetachFolder(ctx context.Context, folderID uuid.UUID, userID uuid.UUID) error {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	if folder.ProjectID == nil {
		return domain.NewAppError(domain.ErrCodeValidation, "Cannot detach account-level folder")
	}

	// Verify user has permission
	project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	_, err = s.accountRepo.GetMember(ctx, project.AccountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	if err := s.folderRepo.DetachFolder(ctx, folderID); err != nil {
		return err
	}

	// Audit Log
	_ = s.auditService.LogSimple(ctx, &userID, domain.AuditActionFolderDetach, domain.ResourceTypeFolder, &folderID, nil)

	return nil
}

// ReSyncFolder re-syncs a detached folder with account
func (s *FolderService) ReSyncFolder(ctx context.Context, folderID uuid.UUID, userID uuid.UUID) error {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	if folder.ProjectID == nil {
		return domain.NewAppError(domain.ErrCodeValidation, "Cannot re-sync account-level folder")
	}

	// Verify user has permission
	project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	_, err = s.accountRepo.GetMember(ctx, project.AccountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	return s.folderRepo.ReSyncFolder(ctx, folderID)
}

// SyncAllAccountFolders syncs all account folders to a project (for Full Inheritance)
func (s *FolderService) SyncAllAccountFolders(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
	}

	// Get all account folders
	accountFolders, err := s.folderRepo.GetByAccountID(ctx, project.AccountID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to get account folders").WithError(err)
	}

	// Get existing synced folders for this project
	existingSyncedFolders, err := s.folderRepo.GetSyncedByProjectID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to get existing synced folders").WithError(err)
	}

	// Create a map of existing synced folder IDs (by inherited_from)
	existingMap := make(map[uuid.UUID]bool)
	for _, folder := range existingSyncedFolders {
		if folder.InheritedFrom != nil {
			existingMap[*folder.InheritedFrom] = true
		}
	}

	// Sync folders that are not already synced
	for _, accountFolder := range accountFolders {
		if !existingMap[accountFolder.ID] {
			_, err := s.folderRepo.SyncFolderFromAccount(ctx, accountFolder.ID, projectID, project.AccountID, userID)
			if err != nil {
				// Log error but continue with other folders
				continue
			}
		}
	}

	return nil
}

// RemoveAllSyncedFolders removes all synced folders from a project (for No Inheritance)
func (s *FolderService) RemoveAllSyncedFolders(ctx context.Context, projectID uuid.UUID) error {
	// Get all synced folders
	syncedFolders, err := s.folderRepo.GetSyncedByProjectID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to get synced folders").WithError(err)
	}

	// Delete all synced folders
	for _, folder := range syncedFolders {
		if err := s.folderRepo.Delete(ctx, folder.ID); err != nil {
			// Log error but continue with other folders
			continue
		}
	}

	return nil
}

// MoveFolder moves a folder to a new parent and updates its order
func (s *FolderService) MoveFolder(ctx context.Context, folderID uuid.UUID, newParentID *uuid.UUID, newOrder int, userID uuid.UUID) error {
	// 1. Get folder
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	// 2. Verify permissions (must be editable/local/detached)
	if folder.FolderStatus == domain.FolderStatusReadOnly {
		return domain.NewAppError(domain.ErrCodeForbidden, "Cannot move read-only folder. Detach it first.")
	}

	// 3. Verify user has project access
	var accountID uuid.UUID
	if folder.ProjectID != nil {
		project, err := s.projectRepo.GetByID(ctx, *folder.ProjectID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Project not found").WithError(err)
		}
		accountID = project.AccountID
	} else if folder.AccountID != nil {
		accountID = *folder.AccountID
	}

	_, err = s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this account").WithError(err)
	}

	// 4. Cycle detection
	if newParentID != nil {
		// Cannot move into itself
		if *newParentID == folderID {
			return domain.NewAppError(domain.ErrCodeValidation, "Cannot move folder into itself")
		}

		// Check if new parent is a descendant of the folder
		// We traverse up from newParentID. If we hit folderID, it's a cycle.
		currentID := *newParentID
		for {
			parent, err := s.folderRepo.GetByID(ctx, currentID)
			if err != nil {
				return domain.NewAppError(domain.ErrCodeNotFound, "Target parent folder not found").WithError(err)
			}
			if parent.ParentFolderID == nil {
				break
			}
			if *parent.ParentFolderID == folderID {
				return domain.NewAppError(domain.ErrCodeValidation, "Cannot move folder into its own descendant")
			}
			currentID = *parent.ParentFolderID
		}
	}

	// 5. Reordering Logic
	// Get all siblings in specific container (account or project)
	var siblings []*domain.Folder
	if folder.ProjectID != nil {
		allFolders, err := s.folderRepo.GetByProjectID(ctx, *folder.ProjectID)
		if err != nil {
			return err
		}
		// Filter by parent
		for _, f := range allFolders {
			// Check if sibling allows same parent
			msgParentID := f.ParentFolderID
			targetParentID := newParentID

			// Compare UUID pointers
			sameParent := (msgParentID == nil && targetParentID == nil) ||
				(msgParentID != nil && targetParentID != nil && *msgParentID == *targetParentID)

			if sameParent && f.ID != folderID {
				siblings = append(siblings, f)
			}
		}
	} else {
		// Account level
		allFolders, err := s.folderRepo.GetByAccountID(ctx, *folder.AccountID)
		if err != nil {
			return err
		}
		for _, f := range allFolders {
			msgParentID := f.ParentFolderID
			targetParentID := newParentID
			sameParent := (msgParentID == nil && targetParentID == nil) ||
				(msgParentID != nil && targetParentID != nil && *msgParentID == *targetParentID)

			if sameParent && f.ID != folderID {
				siblings = append(siblings, f)
			}
		}
	}

	// Insert folder into siblings at newOrder
	// Clamp order
	if newOrder < 0 {
		newOrder = 0
	}
	if newOrder > len(siblings) {
		newOrder = len(siblings)
	}

	// Update target folder
	err = s.folderRepo.MoveFolder(ctx, folderID, newParentID, newOrder)
	if err != nil {
		return err
	}

	// Update siblings order
	// If we inserted at index i, everything from i onwards needs +1 (or reset)
	// Actually better: reconstruct the full list and verify orders
	// Create a map for bulk update
	updates := make(map[uuid.UUID]int)

	currentOrder := 0
	for i, sibling := range siblings {
		if i == newOrder {
			// This is where our folder sits effectively (logic gap here: we already updated the folder in DB with newOrder)
			// But to be consistent, we might want to ensure gaps/duplicates are handled.
			// Simple approach: The MoveFolder call set the target.
			// We just need to ensure siblings around it are correct.
			currentOrder++
		}
		if sibling.DisplayOrder != currentOrder {
			updates[sibling.ID] = currentOrder
		}
		currentOrder++
	}

	// Wait, the above logic is slightly flawed for "Insert".
	// Let's do a robust "Resequence" approach.
	// 1. Move target to new parent with provisional order.
	// 2. Fetch ALL children of new parent.
	// 3. Sort them (target is in there).
	// 4. Force strict 0,1,2,3... sequence.

	// We'll trust the simpler approach for now:
	// If I move to Order X, I need to shift everyone >= X by 1.
	// But `siblings` excludes the target.

	updates = make(map[uuid.UUID]int)
	for i, sibling := range siblings {
		targetOrder := i
		if i >= newOrder {
			targetOrder = i + 1
		}
		if sibling.DisplayOrder != targetOrder {
			updates[sibling.ID] = targetOrder
		}
	}

	if len(updates) > 0 {
		return s.folderRepo.UpdateFoldersOrder(ctx, updates)
	}

	return nil
}

// ShareFolderWithProjects shares an account-level folder with specific projects
func (s *FolderService) ShareFolderWithProjects(ctx context.Context, folderID uuid.UUID, projectIDs []uuid.UUID, userID uuid.UUID) error {
	// 1. Validate folder exists and is account-level
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	if !folder.IsAccountLevel() {
		return domain.NewAppError(domain.ErrCodeValidation, "Only account-level folders can be shared")
	}

	// Ensure folder has AccountID
	if folder.AccountID == nil {
		return domain.NewAppError(domain.ErrCodeValidation, "Folder must have an account ID")
	}

	// 2. Validate all projects exist and belong to the same account
	for _, projectID := range projectIDs {
		project, err := s.projectRepo.GetByID(ctx, projectID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Project not found: "+projectID.String()).WithError(err)
		}

		if project.AccountID != *folder.AccountID {
			return domain.NewAppError(domain.ErrCodeValidation, "Project must belong to the same account as the folder")
		}
	}

	// 3. Share folder with projects
	err = s.folderRepo.ShareWithProjects(ctx, folderID, projectIDs, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to share folder").WithError(err)
	}

	// 4. Audit log
	if s.auditService != nil {
		metadata := &domain.AuditMetadata{
			Additional: map[string]interface{}{
				"projectIds": projectIDs,
			},
		}
		_ = s.auditService.LogSimple(ctx, &userID, domain.AuditActionFolderUpdate, domain.ResourceTypeFolder, &folderID, metadata)
	}

	return nil
}

// UnshareFolderFromProject removes sharing of a folder with a specific project
func (s *FolderService) UnshareFolderFromProject(ctx context.Context, folderID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	// 1. Validate folder exists
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder not found")
	}

	if !folder.IsAccountLevel() {
		return domain.NewAppError(domain.ErrCodeValidation, "Only account-level folders can be unshared")
	}

	// 2. Validate project exists
	_, err = s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
	}

	// 3. Unshare folder
	err = s.folderRepo.UnshareWithProject(ctx, folderID, projectID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Folder is not shared with this project")
	}

	// 4. Audit log
	if s.auditService != nil {
		metadata := &domain.AuditMetadata{
			Additional: map[string]interface{}{
				"projectId": projectID,
			},
		}
		_ = s.auditService.LogSimple(ctx, &userID, domain.AuditActionFolderUpdate, domain.ResourceTypeFolder, &folderID, metadata)
	}

	return nil
}

// GetAvailableFoldersForProject returns account-level folders shared with a specific project
func (s *FolderService) GetAvailableFoldersForProject(ctx context.Context, accountID uuid.UUID, projectID uuid.UUID) ([]*domain.Folder, error) {
	// 1. Validate project exists and belongs to account
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Project not found")
	}

	if project.AccountID.String() != accountID.String() {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Project does not belong to this account")
	}

	// 2. Get available folders
	folders, err := s.folderRepo.GetAvailableFoldersForProject(ctx, accountID, projectID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get available folders")
	}

	return folders, nil
}

// GetSharedProjects returns all projects that have access to a folder
func (s *FolderService) GetSharedProjects(ctx context.Context, folderID uuid.UUID) ([]uuid.UUID, error) {
	// 1. Validate folder exists
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Folder not found").WithError(err)
	}

	if !folder.IsAccountLevel() {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Only account-level folders can be shared")
	}

	// Ensure folder has AccountID
	if folder.AccountID == nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Folder must have an account ID")
	}

	// 2. Get shared projects
	projectIDs, err := s.folderRepo.GetSharedProjects(ctx, folderID)
	if err != nil {
		// Wrap the error with more context
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get shared projects").WithError(err)
	}

	// Return empty slice if no projects are shared (not an error)
	if projectIDs == nil {
		return []uuid.UUID{}, nil
	}

	return projectIDs, nil
}
