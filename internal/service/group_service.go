package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// GroupService handles group-related business logic
type GroupService struct {
	groupRepo   repository.GroupRepository
	accountRepo repository.AccountRepository
	userRepo    repository.UserRepository
}

// NewGroupService creates a new group service
func NewGroupService(
	groupRepo repository.GroupRepository,
	accountRepo repository.AccountRepository,
	userRepo repository.UserRepository,
) *GroupService {
	return &GroupService{
		groupRepo:   groupRepo,
		accountRepo: accountRepo,
		userRepo:    userRepo,
	}
}

// CreateGroupRequest represents a request to create a group
type CreateGroupRequest struct {
	AccountIDs  []uuid.UUID // Multiple accounts this group belongs to
	Name        string
	Description *string
	CreatedBy   uuid.UUID
}

// CreateGroup creates a new group
func (s *GroupService) CreateGroup(ctx context.Context, req CreateGroupRequest) (*domain.Group, error) {
	// Validar nome
	if strings.TrimSpace(req.Name) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Group name is required")
	}

	// Validar que pelo menos uma organização foi fornecida
	if len(req.AccountIDs) == 0 {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "At least one account is required")
	}

	// Verificar se todas as accounts existem e se o usuário é membro de todas
	for _, accountID := range req.AccountIDs {
		_, err := s.accountRepo.GetByID(ctx, accountID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
		}

		// Verificar se usuário é membro da account
		_, err = s.accountRepo.GetMember(ctx, accountID, req.CreatedBy)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of all specified accounts").WithError(err)
		}
	}

	// Verificar se já existe um grupo com o mesmo nome em qualquer uma das accounts
	// (a constraint única é por account_id + name, então cada account pode ter apenas um grupo com o mesmo nome)
	trimmedName := strings.TrimSpace(req.Name)
	for _, accountID := range req.AccountIDs {
		existingGroups, err := s.groupRepo.ListByAccountID(ctx, accountID)
		if err == nil {
			for _, existingGroup := range existingGroups {
				if strings.EqualFold(strings.TrimSpace(existingGroup.Name), trimmedName) {
					return nil, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("A group with the name '%s' already exists in this organization", req.Name))
				}
			}
		}
	}

	// Criar group
	group := &domain.Group{
		ID:          uuid.New(),
		AccountIDs:  req.AccountIDs,
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
		CreatedBy:   req.CreatedBy,
	}

	if err := s.groupRepo.Create(ctx, group, req.AccountIDs); err != nil {
		// Verificar se é erro de constraint única
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") ||
			strings.Contains(err.Error(), "groups_account_id_name_key") {
			return nil, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("A group with the name '%s' already exists in this organization", req.Name))
		}
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create group").WithError(err)
	}

	// Reload group to get account IDs
	group, err := s.groupRepo.GetByID(ctx, group.ID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to reload group").WithError(err)
	}

	return group, nil
}

// GetGroupByID gets a group by ID
func (s *GroupService) GetGroupByID(ctx context.Context, groupID uuid.UUID) (*domain.Group, error) {
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}
	return group, nil
}

// ListGroupsByAccountID lists all groups for an account
func (s *GroupService) ListGroupsByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Group, error) {
	groups, err := s.groupRepo.ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get groups").WithError(err)
	}
	return groups, nil
}

// ListAllGroups lists all groups regardless of account
func (s *GroupService) ListAllGroups(ctx context.Context) ([]*domain.Group, error) {
	groups, err := s.groupRepo.ListAll(ctx)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get groups").WithError(err)
	}
	return groups, nil
}

// AddGroupToAccount associates an existing group with an account
func (s *GroupService) AddGroupToAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	// Verificar se group existe
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	// Verificar se account existe
	_, err = s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	// Verificar se o grupo já está associado à account
	for _, accID := range group.AccountIDs {
		if accID == accountID {
			return domain.NewAppError(domain.ErrCodeValidation, "Group is already associated with this account")
		}
	}

	// Adicionar associação
	if err := s.groupRepo.AddGroupToAccount(ctx, groupID, accountID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to add group to account").WithError(err)
	}

	return nil
}

// UpdateGroupRequest represents a request to update a group
type UpdateGroupRequest struct {
	Name        *string
	Description *string
	AccountIDs  *[]uuid.UUID // Optional: update account associations
}

// UpdateGroup updates a group
func (s *GroupService) UpdateGroup(ctx context.Context, groupID uuid.UUID, req UpdateGroupRequest) (*domain.Group, error) {
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" {
			return nil, domain.NewAppError(domain.ErrCodeValidation, "Group name cannot be empty")
		}
		trimmedName := strings.TrimSpace(*req.Name)

		// Verificar se já existe outro grupo com o mesmo nome nas accounts associadas
		// (excluindo o próprio grupo que está sendo atualizado)
		for _, accountID := range group.AccountIDs {
			existingGroups, err := s.groupRepo.ListByAccountID(ctx, accountID)
			if err == nil {
				for _, existingGroup := range existingGroups {
					// Ignorar o próprio grupo que está sendo atualizado
					if existingGroup.ID != groupID && strings.EqualFold(strings.TrimSpace(existingGroup.Name), trimmedName) {
						return nil, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("A group with the name '%s' already exists in this organization", trimmedName))
					}
				}
			}
		}

		group.Name = trimmedName
	}

	if req.Description != nil {
		group.Description = req.Description
	}

	if err := s.groupRepo.Update(ctx, group); err != nil {
		// Verificar se é erro de constraint única
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") ||
			strings.Contains(err.Error(), "groups_account_id_name_key") {
			return nil, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("A group with the name '%s' already exists in this organization", group.Name))
		}
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update group").WithError(err)
	}

	// Update account associations if provided
	if req.AccountIDs != nil {
		// Validate all accounts exist and user is member
		for _, accountID := range *req.AccountIDs {
			_, err := s.accountRepo.GetByID(ctx, accountID)
			if err != nil {
				return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
			}
		}

		if err := s.groupRepo.SetGroupAccounts(ctx, groupID, *req.AccountIDs); err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update group account associations").WithError(err)
		}
	}

	// Reload group to get updated account IDs
	group, err = s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to reload group").WithError(err)
	}

	return group, nil
}

// DeleteGroup deletes a group
func (s *GroupService) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	_, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	if err := s.groupRepo.Delete(ctx, groupID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete group").WithError(err)
	}

	return nil
}

// AddGroupMemberRequest represents a request to add a member to a group
type AddGroupMemberRequest struct {
	UserID  uuid.UUID
	AddedBy uuid.UUID
}

// AddGroupMember adds a user to a group
func (s *GroupService) AddGroupMember(ctx context.Context, groupID uuid.UUID, req AddGroupMemberRequest) error {
	// Verificar se group existe
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	// Verificar se usuário é membro de pelo menos uma account do grupo
	isMember := false
	for _, accountID := range group.AccountIDs {
		_, err = s.accountRepo.GetMember(ctx, accountID, req.AddedBy)
		if err == nil {
			isMember = true
			break
		}
	}
	if !isMember {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of any account associated with this group").WithError(err)
	}

	// Verificar se usuário a ser adicionado existe
	_, err = s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "User not found").WithError(err)
	}

	// Verificar se usuário a ser adicionado é membro de pelo menos uma account do grupo
	isMember = false
	for _, accountID := range group.AccountIDs {
		_, err = s.accountRepo.GetMember(ctx, accountID, req.UserID)
		if err == nil {
			isMember = true
			break
		}
	}
	if !isMember {
		return domain.NewAppError(domain.ErrCodeValidation, "User must be a member of at least one account associated with this group").WithError(err)
	}

	// Criar member
	member := &domain.GroupMember{
		ID:      uuid.New(),
		GroupID: groupID,
		UserID:  req.UserID,
		AddedBy: req.AddedBy,
	}

	if err := s.groupRepo.AddMember(ctx, member); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to add group member").WithError(err)
	}

	return nil
}

// RemoveGroupMember removes a user from a group
func (s *GroupService) RemoveGroupMember(ctx context.Context, groupID, userID uuid.UUID) error {
	// Verificar se group existe
	_, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	if err := s.groupRepo.RemoveMember(ctx, groupID, userID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to remove group member").WithError(err)
	}

	return nil
}

// ListGroupMembers lists all members of a group
func (s *GroupService) ListGroupMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMember, error) {
	// Verificar se group existe
	_, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	members, err := s.groupRepo.ListMembersByGroupID(ctx, groupID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get group members").WithError(err)
	}

	return members, nil
}

// RemoveGroupFromAccount removes a group from an account (unlinks the association)
func (s *GroupService) RemoveGroupFromAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	// Verificar se group existe
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
	}

	// Verificar se account existe
	_, err = s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	// Verificar se o grupo está associado à account
	isAssociated := false
	for _, accID := range group.AccountIDs {
		if accID == accountID {
			isAssociated = true
			break
		}
	}

	if !isAssociated {
		return domain.NewAppError(domain.ErrCodeValidation, "Group is not associated with this account")
	}

	// Remover associação
	if err := s.groupRepo.RemoveGroupFromAccount(ctx, groupID, accountID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to remove group from account").WithError(err)
	}

	return nil
}
