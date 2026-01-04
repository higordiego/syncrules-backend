package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.uber.org/zap"
)

// InviteHandler handles HTTP requests for invites
type InviteHandler struct {
	inviteService *service.InviteService
}

// NewInviteHandler creates a new invite handler
func NewInviteHandler(inviteService *service.InviteService) *InviteHandler {
	return &InviteHandler{
		inviteService: inviteService,
	}
}

// CreateInvite creates a new invite
// @Summary      Create invite
// @Description  Create a new invite for a user to join the account
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        request body object true "Invite creation request" SchemaExample({"email": "user@example.com", "role": "member", "groupId": "uuid"})
// @Success      201  {object}  map[string]interface{}  "Invite created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /invites [post]
func (h *InviteHandler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "invite.create")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	// AccountID comes from context (set by AccountScopingMiddleware)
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

	// Permission check is done in the service layer (InviteService.CreateInvite)

	var req struct {
		Email     string  `json:"email"`
		GroupID   *string `json:"groupId,omitempty"`
		Role      string  `json:"role"`
		ExpiresIn *int    `json:"expiresIn,omitempty"` // Days until expiration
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

	var groupID *uuid.UUID

	// Parse group ID if provided
	if req.GroupID != nil {
		parsedID, err := uuid.Parse(*req.GroupID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_GROUP_ID",
					"message": "Invalid group ID",
				},
			})
			return
		}
		groupID = &parsedID
	}

	// Parse role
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

	// Parse expires in
	var expiresIn time.Duration
	if req.ExpiresIn != nil {
		expiresIn = time.Duration(*req.ExpiresIn) * 24 * time.Hour
	}

	invite, err := h.inviteService.CreateInvite(ctx, service.CreateInviteRequest{
		Email:     req.Email,
		AccountID: &accountID, // Always from context (X-Account-Id header)
		GroupID:   groupID,
		Role:      role,
		InvitedBy: userID,
		ExpiresIn: expiresIn,
	})
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create invite", zap.Error(err))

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
				"code":    "INVITE_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    invite,
	})
}

// GetPendingInvitesByEmail gets all pending invites for an email
// @Summary      Get pending invites by email
// @Description  Get all pending invites for a specific email address
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        email query string true "Email address"
// @Success      200  {object}  map[string]interface{}  "Pending invites retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Email parameter required"
// @Security     BearerAuth
// @Router       /invites/pending [get]
func (h *InviteHandler) GetPendingInvitesByEmail(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "invite.get_pending")
	defer span.End()

	email := r.URL.Query().Get("email")
	if email == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_EMAIL",
				"message": "Email parameter is required",
			},
		})
		return
	}

	invites, err := h.inviteService.GetPendingInvitesByEmail(ctx, email)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to get pending invites by email", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVITES_GET_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    invites,
	})
}

// AcceptInvite accepts an invite
// @Summary      Accept invite
// @Description  Accept a pending invite
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        id path string true "Invite ID"
// @Success      200  {object}  map[string]interface{}  "Invite accepted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid invite ID"
// @Failure      404  {object}  map[string]interface{}  "Invite not found"
// @Security     BearerAuth
// @Router       /invites/{id}/accept [post]
func (h *InviteHandler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "invite.accept")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	inviteID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid invite ID",
			},
		})
		return
	}

	err = h.inviteService.AcceptInvite(ctx, inviteID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to accept invite", zap.Error(err))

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
				"code":    "INVITE_ACCEPT_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Invite accepted successfully",
	})
}

// GetPendingInvitesForUser gets all pending invites for the logged-in user
// @Summary      Get my pending invites
// @Description  Get all pending invites for the currently authenticated user
// @Tags         invites
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Pending invites retrieved successfully"
// @Security     BearerAuth
// @Router       /invites/my-pending [get]
func (h *InviteHandler) GetPendingInvitesForUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "invite.get_pending_for_user")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	invites, err := h.inviteService.GetPendingInvitesByUserID(ctx, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to get pending invites for user", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeAuthRequired, domain.ErrCodeAuthInvalid:
				statusCode = http.StatusUnauthorized
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVITES_GET_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    invites,
	})
}

// RejectInvite rejects an invite
// @Summary      Reject invite
// @Description  Reject a pending invite
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        id path string true "Invite ID"
// @Success      200  {object}  map[string]interface{}  "Invite rejected successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid invite ID"
// @Failure      404  {object}  map[string]interface{}  "Invite not found"
// @Security     BearerAuth
// @Router       /invites/{id}/reject [post]
func (h *InviteHandler) RejectInvite(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "invite.reject")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	inviteID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid invite ID",
			},
		})
		return
	}

	err = h.inviteService.RejectInvite(ctx, inviteID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to reject invite", zap.Error(err))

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
				"code":    "INVITE_REJECT_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Invite rejected successfully",
	})
}
