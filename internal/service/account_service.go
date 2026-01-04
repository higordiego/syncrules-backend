package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// AccountService handles account business logic
type AccountService struct {
	accountRepo repository.AccountRepository
	userRepo    repository.UserRepository
}

// NewAccountService creates a new account service
func NewAccountService(accountRepo repository.AccountRepository, userRepo repository.UserRepository) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
		userRepo:    userRepo,
	}
}

// CreateAccountRequest represents a request to create an account
type CreateAccountRequest struct {
	Name      string `json:"name"`
	CreatedBy uuid.UUID
}

// CreateAccount creates a new account for a user
// REGRAS DE NEGÓCIO:
// - Cada usuário pode criar múltiplas organizações
// - Nome deve ser único por usuário (slug único globalmente)
// - Criador automaticamente vira owner
// - Primeira organização criada pode ser definida como padrão
func (s *AccountService) CreateAccount(ctx context.Context, req CreateAccountRequest) (*domain.Account, error) {
	// Validar nome
	if strings.TrimSpace(req.Name) == "" {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Account name is required")
	}

	// Verificar se usuário existe
	_, err := s.userRepo.GetByID(ctx, req.CreatedBy)
	if err != nil {
		// Se o usuário não existe mas o token era "válido" (veio do middleware),
		// tratamos como erro de autenticação para forçar o deslogue no frontend.
		return nil, domain.NewAppError(domain.ErrCodeAuthRequired, "User associated with session not found in database").WithError(err)
	}

	// Gerar slug único
	baseSlug := domain.GenerateAccountSlug(req.Name)
	slug := baseSlug
	counter := 1

	// Verificar se slug já existe e gerar um único
	for {
		_, err := s.accountRepo.GetBySlug(ctx, slug)
		if err != nil {
			// Slug não existe, podemos usar
			break
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
		counter++
	}

	// Criar account
	account := &domain.Account{
		ID:        uuid.New(),
		Name:      strings.TrimSpace(req.Name),
		Slug:      slug,
		CreatedBy: req.CreatedBy,
		Plan:      domain.GetDefaultPlan(),
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create account").WithError(err)
	}

	// Adicionar criador como owner automaticamente
	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: account.ID,
		UserID:    req.CreatedBy,
		Role:      domain.AccountRoleOwner,
	}

	if err := s.accountRepo.AddMember(ctx, member); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to add creator as account member").WithError(err)
	}

	return account, nil
}

// GetAccountByID gets an account by ID
func (s *AccountService) GetAccountByID(ctx context.Context, accountID uuid.UUID) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}
	return account, nil
}

// GetAccountsByUserID gets all accounts for a user
func (s *AccountService) GetAccountsByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	accounts, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get accounts").WithError(err)
	}
	return accounts, nil
}

// UpdateAccount updates an account
func (s *AccountService) UpdateAccount(ctx context.Context, accountID uuid.UUID, name string, plan domain.Plan) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	if strings.TrimSpace(name) != "" {
		account.Name = strings.TrimSpace(name)
		// Regenerar slug se nome mudou
		account.Slug = domain.GenerateAccountSlug(account.Name)
	}

	if plan.IsValid() {
		account.Plan = plan
	}

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update account").WithError(err)
	}

	return account, nil
}

// GetAccountMember gets a user's membership in an account
func (s *AccountService) GetAccountMember(ctx context.Context, accountID, userID uuid.UUID) (*domain.AccountMember, error) {
	member, err := s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "User is not a member of this account").WithError(err)
	}
	return member, nil
}

// DeleteAccount deletes an account (soft delete)
func (s *AccountService) DeleteAccount(ctx context.Context, accountID uuid.UUID, userID uuid.UUID) error {
	// Verificar se account existe
	_, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	// Verificar se usuário é membro da organização
	member, err := s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeForbidden, "User is not a member of this organization").WithError(err)
	}

	// Verificar se usuário é owner
	if member.Role != domain.AccountRoleOwner {
		return domain.NewAppError(domain.ErrCodeForbidden, "Only organization owners can delete organizations").WithError(err)
	}

	// Verificar se é a última organização do usuário
	userAccounts, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to get user accounts").WithError(err)
	}

	if len(userAccounts) <= 1 {
		return domain.NewAppError(domain.ErrCodeValidation, "Cannot delete the last organization. You must have at least one organization.").WithError(err)
	}

	// Soft delete
	if err := s.accountRepo.Delete(ctx, accountID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete account").WithError(err)
	}

	return nil
}

// GetAccountMembers gets all members of an account
func (s *AccountService) GetAccountMembers(ctx context.Context, accountID uuid.UUID) ([]*domain.AccountMember, error) {
	members, err := s.accountRepo.GetMembers(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to get account members").WithError(err)
	}
	return members, nil
}

// AddAccountMember adds a user to an account
func (s *AccountService) AddAccountMember(ctx context.Context, accountID, userID uuid.UUID, role domain.AccountRole) error {
	// Verificar se account existe
	_, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	// Verificar se usuário existe
	_, err = s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "User not found").WithError(err)
	}

	// Validar role
	if !role.IsValid() {
		return domain.NewAppError(domain.ErrCodeValidation, "Invalid role")
	}

	// Criar member
	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID,
		Role:      role,
	}

	if err := s.accountRepo.AddMember(ctx, member); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to add member").WithError(err)
	}

	return nil
}

// RemoveAccountMember removes a user from an account
func (s *AccountService) RemoveAccountMember(ctx context.Context, accountID, userID uuid.UUID) error {
	// Verificar se member existe
	_, err := s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Member not found").WithError(err)
	}

	if err := s.accountRepo.RemoveMember(ctx, accountID, userID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to remove member").WithError(err)
	}

	return nil
}

// UpdateAccountMemberRole updates a member's role in an account
func (s *AccountService) UpdateAccountMemberRole(ctx context.Context, accountID, userID uuid.UUID, role domain.AccountRole) error {
	// Verificar se member existe
	_, err := s.accountRepo.GetMember(ctx, accountID, userID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Member not found").WithError(err)
	}

	// Validar role
	if !role.IsValid() {
		return domain.NewAppError(domain.ErrCodeValidation, "Invalid role")
	}

	if err := s.accountRepo.UpdateMemberRole(ctx, accountID, userID, role); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to update member role").WithError(err)
	}

	return nil
}

// SearchMembersByEmail searches for account members by email (partial match)
func (s *AccountService) SearchMembersByEmail(ctx context.Context, accountID uuid.UUID, emailQuery string) ([]*domain.AccountMember, error) {
	// Verificar se account existe
	_, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "Account not found").WithError(err)
	}

	members, err := s.accountRepo.SearchMembersByEmail(ctx, accountID, emailQuery)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to search members").WithError(err)
	}

	return members, nil
}
