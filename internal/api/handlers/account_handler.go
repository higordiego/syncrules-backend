package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

// AccountHandler handles account requests
type AccountHandler struct {
	accountService *service.AccountService
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(accountService *service.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

// CreateAccount handles account creation
// @Summary      Create a new account
// @Description  Create a new account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        request body object true "Account creation request" SchemaExample({"name": "My Organization"})
// @Success      201  {object}  map[string]interface{}  "Account created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Security     BearerAuth
// @Router       /accounts [post]
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.create")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
			},
		})
		return
	}

	account, err := h.accountService.CreateAccount(ctx, service.CreateAccountRequest{
		Name:      req.Name,
		CreatedBy: userID,
	})

	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create account", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			case domain.ErrCodeAuthRequired, domain.ErrCodeAuthInvalid:
				statusCode = http.StatusUnauthorized
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("account.id", account.ID.String()),
		attribute.String("account.name", account.Name),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    account,
	})
}

// GetAccount gets an account by ID
// @Summary      Get account by ID
// @Description  Retrieve an account by its ID
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Success      200  {object}  map[string]interface{}  "Account retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid account ID"
// @Failure      404  {object}  map[string]interface{}  "Account not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id} [get]
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.get")
	defer span.End()

	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	account, err := h.accountService.GetAccountByID(ctx, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    account,
	})
}

// ListAccounts lists all accounts for the current user
// @Summary      List all accounts
// @Description  Retrieve all accounts/organizations for the current user
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Accounts retrieved successfully"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Security     BearerAuth
// @Router       /accounts [get]
func (h *AccountHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.list")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	accounts, err := h.accountService.GetAccountsByUserID(ctx, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    accounts,
	})
}

// UpdateAccount updates an account
// @Summary      Update account
// @Description  Update an existing account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        request body object true "Account update request" SchemaExample({"name": "Updated Name", "plan": "pro"})
// @Success      200  {object}  map[string]interface{}  "Account updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Failure      404  {object}  map[string]interface{}  "Account not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id} [put]
func (h *AccountHandler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.update")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	// Verificar se usuário tem permissão para atualizar (owner/admin)
	member, err := h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil || !member.Role.CanManageAccount() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to update this organization. Only owners and admins can update.",
			},
		})
		return
	}

	var req struct {
		Name string `json:"name"`
		Plan string `json:"plan"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
			},
		})
		return
	}

	var plan domain.Plan
	if req.Plan != "" {
		plan = domain.Plan(req.Plan)
		if !plan.IsValid() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PLAN",
					"message": "Invalid plan type",
				},
			})
			return
		}
	}

	account, err := h.accountService.UpdateAccount(ctx, accountID, req.Name, plan)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update account", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			case domain.ErrCodeAuthRequired, domain.ErrCodeAuthInvalid:
				statusCode = http.StatusUnauthorized
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_UPDATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("account.id", account.ID.String()),
		attribute.String("account.name", account.Name),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    account,
	})
}

// DeleteAccount deletes an account (soft delete)
// @Summary      Delete account
// @Description  Delete an account/organization (soft delete, only owners can delete)
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Success      200  {object}  map[string]interface{}  "Account deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid account ID"
// @Failure      403  {object}  map[string]interface{}  "Forbidden - Only owners can delete"
// @Failure      404  {object}  map[string]interface{}  "Account not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id} [delete]
func (h *AccountHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.delete")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	// Verificar se usuário é owner da organização
	member, err := h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to delete this organization",
			},
		})
		return
	}

	// Apenas owners podem deletar
	if member.Role != domain.AccountRoleOwner {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "Only organization owners can delete organizations",
			},
		})
		return
	}

	err = h.accountService.DeleteAccount(ctx, accountID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to delete account", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			case domain.ErrCodeAuthRequired, domain.ErrCodeAuthInvalid:
				statusCode = http.StatusUnauthorized
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_DELETE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("account.id", accountID.String()),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Account deleted successfully",
	})
}

// GetAccountMembers gets all members of an account
// @Summary      Get account members
// @Description  Retrieve all members of an account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Success      200  {object}  map[string]interface{}  "Members retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid account ID"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/members [get]
func (h *AccountHandler) GetAccountMembers(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.get_members")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	// Verificar se usuário é membro da organização
	_, err = h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to view members of this organization",
			},
		})
		return
	}

	members, err := h.accountService.GetAccountMembers(ctx, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_MEMBERS_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    members,
	})
}

// GetAccountMembersFromContext gets all members of the account from context (X-Account-Id header)
// @Summary      Get account members from context
// @Description  Retrieve all members of the account from X-Account-Id header
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Members retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid account ID"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /members [get]
func (h *AccountHandler) GetAccountMembersFromContext(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.get_members_from_context")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	// Get account ID from context (injected by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "VALIDATION_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	// Verificar se usuário é membro da organização
	_, err = h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to view members of this organization",
			},
		})
		return
	}

	members, err := h.accountService.GetAccountMembers(ctx, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_MEMBERS_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    members,
	})
}

// AddAccountMember adds a user to an account
// @Summary      Add account member
// @Description  Add a user as a member to an account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        request body object true "Add member request" SchemaExample({"userId": "uuid", "role": "member"})
// @Success      201  {object}  map[string]interface{}  "Member added successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/members [post]
func (h *AccountHandler) AddAccountMember(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.add_member")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	// Verificar se usuário tem permissão para adicionar membros
	member, err := h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil || !member.Role.CanManageAccount() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to add members to this organization",
			},
		})
		return
	}

	var req struct {
		UserID string `json:"userId"`
		Role   string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
			},
		})
		return
	}

	memberUserID, err := uuid.Parse(req.UserID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_USER_ID",
				"message": "Invalid user ID",
			},
		})
		return
	}

	role := domain.AccountRole(req.Role)
	if !role.IsValid() {
		role = domain.AccountRoleMember // Default
	}

	err = h.accountService.AddAccountMember(ctx, accountID, memberUserID, role)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to add account member", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_MEMBER_ADD_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Member added successfully",
	})
}

// RemoveAccountMember removes a user from an account
// @Summary      Remove account member
// @Description  Remove a user from an account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        userId path string true "User ID"
// @Success      200  {object}  map[string]interface{}  "Member removed successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid ID or cannot remove last owner"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/members/{userId} [delete]
func (h *AccountHandler) RemoveAccountMember(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.remove_member")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	memberUserID, err := uuid.Parse(vars["userId"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_USER_ID",
				"message": "Invalid user ID",
			},
		})
		return
	}

	// Verificar se usuário tem permissão para remover membros
	member, err := h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil || !member.Role.CanManageAccount() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to remove members from this organization",
			},
		})
		return
	}

	// Não permitir remover o último owner (qualquer owner, não apenas o próprio usuário)
	targetMember, err := h.accountService.GetAccountMember(ctx, accountID, memberUserID)
	if err == nil && targetMember.Role == domain.AccountRoleOwner {
		// Verificar se há outros owners
		allMembers, _ := h.accountService.GetAccountMembers(ctx, accountID)
		ownerCount := 0
		for _, m := range allMembers {
			if m.Role == domain.AccountRoleOwner {
				ownerCount++
			}
		}
		if ownerCount <= 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "CANNOT_REMOVE_LAST_OWNER",
					"message": "Cannot remove the last owner of the organization. Assign another owner first.",
				},
			})
			return
		}
	}

	err = h.accountService.RemoveAccountMember(ctx, accountID, memberUserID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to remove account member", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_MEMBER_REMOVE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Member removed successfully",
	})
}

// UpdateAccountMemberRole updates a member's role
// @Summary      Update member role
// @Description  Update the role of a member in an account/organization
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        userId path string true "User ID"
// @Param        request body object true "Update role request" SchemaExample({"role": "admin"})
// @Success      200  {object}  map[string]interface{}  "Member role updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error or cannot remove last owner"
// @Failure      403  {object}  map[string]interface{}  "Forbidden"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/members/{userId}/role [put]
func (h *AccountHandler) UpdateAccountMemberRole(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.update_member_role")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	memberUserID, err := uuid.Parse(vars["userId"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_USER_ID",
				"message": "Invalid user ID",
			},
		})
		return
	}

	// Verificar se usuário tem permissão para atualizar roles
	member, err := h.accountService.GetAccountMember(ctx, accountID, userID)
	if err != nil || !member.Role.CanManageAccount() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to update member roles",
			},
		})
		return
	}

	var req struct {
		Role string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
			},
		})
		return
	}

	role := domain.AccountRole(req.Role)
	if !role.IsValid() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ROLE",
				"message": "Invalid role",
			},
		})
		return
	}

	// Não permitir remover o último owner
	// Se está tentando mudar de owner para outro role
	if role != domain.AccountRoleOwner {
		targetMember, err := h.accountService.GetAccountMember(ctx, accountID, memberUserID)
		if err == nil && targetMember.Role == domain.AccountRoleOwner {
			allMembers, _ := h.accountService.GetAccountMembers(ctx, accountID)
			ownerCount := 0
			for _, m := range allMembers {
				if m.Role == domain.AccountRoleOwner {
					ownerCount++
				}
			}
			if ownerCount <= 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "CANNOT_REMOVE_LAST_OWNER",
						"message": "Cannot change role of the last owner. You must assign another owner first.",
					},
				})
				return
			}
		}
	}

	// Não permitir que um owner remova ele mesmo de owner sem outro owner
	if role != domain.AccountRoleOwner && memberUserID == userID {
		targetMember, err := h.accountService.GetAccountMember(ctx, accountID, memberUserID)
		if err == nil && targetMember.Role == domain.AccountRoleOwner {
			allMembers, _ := h.accountService.GetAccountMembers(ctx, accountID)
			ownerCount := 0
			for _, m := range allMembers {
				if m.Role == domain.AccountRoleOwner {
					ownerCount++
				}
			}
			if ownerCount <= 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error": map[string]interface{}{
						"code":    "CANNOT_REMOVE_YOURSELF_FROM_OWNER",
						"message": "You cannot remove yourself from owner role. Assign another owner first.",
					},
				})
				return
			}
		}
	}

	err = h.accountService.UpdateAccountMemberRole(ctx, accountID, memberUserID, role)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update account member role", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "ACCOUNT_MEMBER_ROLE_UPDATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Member role updated successfully",
	})
}

// SearchMembers searches for account members by email (partial match)
// @Summary      Search account members
// @Description  Search for account members by email (partial match)
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        email query string true "Email search query"
// @Success      200  {object}  map[string]interface{}  "Members found"
// @Failure      400  {object}  map[string]interface{}  "Invalid request"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/members/search [get]
func (h *AccountHandler) SearchMembers(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "account.search_members")
	defer span.End()

	vars := mux.Vars(r)
	accountID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid account ID",
			},
		})
		return
	}

	emailQuery := r.URL.Query().Get("email")
	if emailQuery == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Email query parameter is required",
			},
		})
		return
	}

	members, err := h.accountService.SearchMembersByEmail(ctx, accountID, emailQuery)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to search members", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "MEMBERS_SEARCH_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    members,
	})
}
