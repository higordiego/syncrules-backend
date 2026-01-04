package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// InviteService handles invite-related business logic
type InviteService struct {
	inviteRepo  repository.InviteRepository
	accountRepo repository.AccountRepository
	groupRepo   repository.GroupRepository
	userRepo    repository.UserRepository
	accountSvc  *AccountService
	groupSvc    *GroupService
}

// NewInviteService creates a new invite service
func NewInviteService(
	inviteRepo repository.InviteRepository,
	accountRepo repository.AccountRepository,
	groupRepo repository.GroupRepository,
	userRepo repository.UserRepository,
	accountSvc *AccountService,
	groupSvc *GroupService,
) *InviteService {
	return &InviteService{
		inviteRepo:  inviteRepo,
		accountRepo: accountRepo,
		groupRepo:   groupRepo,
		userRepo:    userRepo,
		accountSvc:  accountSvc,
		groupSvc:    groupSvc,
	}
}

// CreateInviteRequest represents a request to create an invite
type CreateInviteRequest struct {
	Email     string
	AccountID *uuid.UUID
	GroupID   *uuid.UUID
	Role      domain.AccountRole
	InvitedBy uuid.UUID
	ExpiresIn time.Duration // Duration until expiration (default 7 days)
}

// CreateInvite creates a new invite
func (s *InviteService) CreateInvite(ctx context.Context, req CreateInviteRequest) (*domain.Invite, error) {
	// Validar email
	if req.Email == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Email is required")
	}

	// Verificar se usuário tem permissão para criar convites (owner/admin)
	if req.AccountID != nil {
		member, err := s.accountRepo.GetMember(ctx, *req.AccountID, req.InvitedBy)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "You are not a member of this organization")
		}
		if !member.Role.CanManageAccount() {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Only owners and admins can create invites")
		}
	}

	// Validar que é para account ou group, mas não ambos
	if (req.AccountID == nil && req.GroupID == nil) || (req.AccountID != nil && req.GroupID != nil) {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Invite must be for either an account or a group, but not both")
	}

	// Verificar se usuário já existe
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "User already exists. Use add member instead.")
	}

	// Verificar se já existe convite pendente para este email e target
	var existingInvites []*domain.Invite
	if req.AccountID != nil {
		existingInvites, _ = s.inviteRepo.GetByAccountID(ctx, *req.AccountID)
	} else if req.GroupID != nil {
		existingInvites, _ = s.inviteRepo.GetByGroupID(ctx, *req.GroupID)
	}

	for _, invite := range existingInvites {
		if invite.Email == req.Email && invite.Status == domain.InviteStatusPending && !invite.IsExpired() {
			return nil, domain.NewAppError(domain.ErrCodeValidation, "Pending invite already exists for this email")
		}
	}

	// Definir expiração padrão (7 dias)
	expiresIn := req.ExpiresIn
	if expiresIn == 0 {
		expiresIn = 7 * 24 * time.Hour
	}

	// Criar invite
	invite := &domain.Invite{
		ID:        uuid.New(),
		Email:     req.Email,
		AccountID: req.AccountID,
		GroupID:   req.GroupID,
		Role:      req.Role,
		InvitedBy: req.InvitedBy,
		Status:    domain.InviteStatusPending,
		ExpiresAt: time.Now().Add(expiresIn),
	}

	if err := s.inviteRepo.Create(ctx, invite); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create invite").WithError(err)
	}

	return invite, nil
}

// AcceptInvite accepts an invite and adds the user to the account/group
func (s *InviteService) AcceptInvite(ctx context.Context, inviteID uuid.UUID, userID uuid.UUID) error {
	invite, err := s.inviteRepo.GetByID(ctx, inviteID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Invite not found").WithError(err)
	}

	// Verificar se pode ser aceito
	if !invite.CanBeAccepted() {
		return domain.NewAppError(domain.ErrCodeValidation, "Invite cannot be accepted")
	}

	// Verificar se o email do usuário corresponde ao convite
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "User not found").WithError(err)
	}

	if user.Email != invite.Email {
		return domain.NewAppError(domain.ErrCodeForbidden, "Invite email does not match user email")
	}

	// Aceitar convite
	if err := s.inviteRepo.AcceptInvite(ctx, inviteID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to accept invite").WithError(err)
	}

	// Adicionar usuário à organização ou grupo
	if invite.AccountID != nil {
		// Adicionar à organização
		member := &domain.AccountMember{
			ID:        uuid.New(),
			AccountID: *invite.AccountID,
			UserID:    userID,
			Role:      invite.Role,
		}
		if err := s.accountRepo.AddMember(ctx, member); err != nil {
			// Reverter aceitação do convite
			invite.Status = domain.InviteStatusPending
			s.inviteRepo.Update(ctx, invite)
			return domain.NewAppError(domain.ErrCodeInternal, "Failed to add user to account").WithError(err)
		}
	} else if invite.GroupID != nil {
		// Adicionar ao grupo
		// Primeiro verificar se usuário é membro de pelo menos uma das organizações do grupo
		group, err := s.groupRepo.GetByID(ctx, *invite.GroupID)
		if err != nil {
			return domain.NewAppError(domain.ErrCodeNotFound, "Group not found").WithError(err)
		}

		// Verificar se usuário é membro de pelo menos uma das organizações associadas ao grupo
		if len(group.AccountIDs) == 0 {
			return domain.NewAppError(domain.ErrCodeValidation, "Group is not associated with any account")
		}

		isMember := false
		for _, accountID := range group.AccountIDs {
			_, err = s.accountRepo.GetMember(ctx, accountID, userID)
			if err == nil {
				isMember = true
				break
			}
		}

		if !isMember {
			return domain.NewAppError(domain.ErrCodeValidation, "User must be a member of at least one account associated with the group before being added to the group").WithError(err)
		}

		member := &domain.GroupMember{
			ID:      uuid.New(),
			GroupID: *invite.GroupID,
			UserID:  userID,
			AddedBy: invite.InvitedBy,
		}
		if err := s.groupRepo.AddMember(ctx, member); err != nil {
			// Reverter aceitação do convite
			invite.Status = domain.InviteStatusPending
			s.inviteRepo.Update(ctx, invite)
			return domain.NewAppError(domain.ErrCodeInternal, "Failed to add user to group").WithError(err)
		}
	}

	return nil
}

// GetPendingInvitesByEmail gets all pending invites for an email
func (s *InviteService) GetPendingInvitesByEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	invites, err := s.inviteRepo.GetPendingByEmail(ctx, email)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get pending invites").WithError(err)
	}
	return invites, nil
}

// GetPendingInvitesByUserEmail gets all pending invites for a logged-in user
func (s *InviteService) GetPendingInvitesByUserEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	invites, err := s.inviteRepo.GetPendingByUserEmail(ctx, email)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get pending invites").WithError(err)
	}
	return invites, nil
}

// GetPendingInvitesByUserID gets all pending invites for a logged-in user by user ID
func (s *InviteService) GetPendingInvitesByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Invite, error) {
	// Validate userID is not nil
	if userID == uuid.Nil {
		return nil, domain.NewAppError(domain.ErrCodeAuthRequired, "User ID not found in request context")
	}

	// Get user to get email
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		// Se o usuário não existe mas o token era "válido" (veio do middleware),
		// tratamos como erro de autenticação para forçar o deslogue no frontend.
		return nil, domain.NewAppError(domain.ErrCodeAuthRequired, "User associated with token not found in database").WithError(err)
	}

	invites, err := s.inviteRepo.GetPendingByUserEmail(ctx, user.Email)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get pending invites").WithError(err)
	}
	return invites, nil
}

// RejectInvite rejects an invite (marks it as cancelled)
func (s *InviteService) RejectInvite(ctx context.Context, inviteID uuid.UUID, userID uuid.UUID) error {
	// Verificar se convite existe
	invite, err := s.inviteRepo.GetByID(ctx, inviteID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Invite not found").WithError(err)
	}

	// Verificar se o email do usuário corresponde ao convite
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "User not found").WithError(err)
	}

	if user.Email != invite.Email {
		return domain.NewAppError(domain.ErrCodeForbidden, "Invite email does not match user email")
	}

	// Rejeitar convite
	if err := s.inviteRepo.RejectInvite(ctx, inviteID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to reject invite").WithError(err)
	}

	return nil
}
