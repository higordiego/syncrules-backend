package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/handlers/dto"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/api/utils"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.uber.org/zap"
)

// GroupHandler handles HTTP requests for groups
type GroupHandler struct {
	groupService *service.GroupService
}

// NewGroupHandler creates a new group handler
func NewGroupHandler(groupService *service.GroupService) *GroupHandler {
	return &GroupHandler{
		groupService: groupService,
	}
}

// CreateGroup creates a new group
// @Summary      Create a new group
// @Description  Create a new group within the current account
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateGroupRequest true "Group creation request"
// @Success      201  {object}  map[string]interface{}  "Group created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      500  {object}  map[string]interface{}  "Internal server error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups [post]
func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.create")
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

	var req dto.CreateGroupRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteValidationError(w, err)
		return
	}

	// Group is always created for the account from header
	group, err := h.groupService.CreateGroup(ctx, service.CreateGroupRequest{
		AccountIDs:  []uuid.UUID{accountID}, // Always from context (X-Account-Id header)
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   userID,
	})
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create group", zap.Error(err))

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
				"code":    "GROUP_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

// GetGroup gets a group by ID
// @Summary      Get group by ID
// @Description  Retrieve a group by its ID
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Group ID"
// @Success      200  {object}  map[string]interface{}  "Group retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid group ID"
// @Failure      404  {object}  map[string]interface{}  "Group not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id} [get]
func (h *GroupHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.get")
	defer span.End()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid group ID",
			},
		})
		return
	}

	group, err := h.groupService.GetGroupByID(ctx, groupID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to get group", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_GET_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

// ListGroups lists all groups for an account
// @Summary      List groups for account
// @Description  List all groups for a specific account
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Success      200  {object}  map[string]interface{}  "Groups retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid account ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/groups [get]
func (h *GroupHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.list")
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

	groups, err := h.groupService.ListGroupsByAccountID(ctx, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUPS_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    groups,
	})
}

// UpdateGroup updates a group
// @Summary      Update a group
// @Description  Update an existing group
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Group ID"
// @Param        request body dto.UpdateGroupRequest true "Group update request"
// @Success      200  {object}  map[string]interface{}  "Group updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      404  {object}  map[string]interface{}  "Group not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id} [put]
func (h *GroupHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.update")
	defer span.End()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeValidation, "Invalid group ID"))
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	var req dto.UpdateGroupRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteValidationError(w, err)
		return
	}

	// Service expects pointers for optional fields
	var namePtr *string
	if req.Name != "" {
		namePtr = &req.Name
	}
	accountIDs := []uuid.UUID{accountID}

	group, err := h.groupService.UpdateGroup(ctx, groupID, service.UpdateGroupRequest{
		AccountIDs:  &accountIDs, // Always from context
		Name:        namePtr,
		Description: req.Description,
	})
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update group", zap.Error(err))
		utils.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
	})
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update group", zap.Error(err))
		utils.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

// DeleteGroup deletes a group
// @Summary      Delete group
// @Description  Delete a group by ID
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Group ID"
// @Success      200  {object}  map[string]interface{}  "Group deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid group ID"
// @Failure      404  {object}  map[string]interface{}  "Group not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id} [delete]
func (h *GroupHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.delete")
	defer span.End()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid group ID",
			},
		})
		return
	}

	err = h.groupService.DeleteGroup(ctx, groupID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to delete group", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_DELETE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Group deleted successfully",
	})
}

// AddGroupMember adds a user to a group
// @Summary      Add group member
// @Description  Add a user to a group
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Group ID"
// @Param        request body object true "Add member request" SchemaExample({"userId": "uuid"})
// @Success      201  {object}  map[string]interface{}  "Member added successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id}/members [post]
func (h *GroupHandler) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.add_member")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid group ID",
			},
		})
		return
	}

	var req struct {
		UserID string `json:"userId"`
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

	err = h.groupService.AddGroupMember(ctx, groupID, service.AddGroupMemberRequest{
		UserID:  memberUserID,
		AddedBy: userID,
	})
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to add group member", zap.Error(err))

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
				"code":    "GROUP_MEMBER_ADD_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Member added to group successfully",
	})
}

// RemoveGroupMember removes a user from a group
// @Summary      Remove group member
// @Description  Remove a user from a group
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Group ID"
// @Param        userId path string true "User ID"
// @Success      200  {object}  map[string]interface{}  "Member removed successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id}/members/{userId} [delete]
func (h *GroupHandler) RemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.remove_member")
	defer span.End()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid group ID",
			},
		})
		return
	}

	userID, err := uuid.Parse(vars["userId"])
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

	err = h.groupService.RemoveGroupMember(ctx, groupID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to remove group member", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_MEMBER_REMOVE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Member removed from group successfully",
	})
}

// ListGroupMembers lists all members of a group
// @Summary      List group members
// @Description  List all members of a group
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Group ID"
// @Success      200  {object}  map[string]interface{}  "Group members retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid group ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups/{id}/members [get]
func (h *GroupHandler) ListGroupMembers(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.list_members")
	defer span.End()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid group ID",
			},
		})
		return
	}

	members, err := h.groupService.ListGroupMembers(ctx, groupID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_MEMBERS_LIST_FAILED",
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

// ListAllGroups lists all groups (not filtered by account)
// @Summary      List all groups
// @Description  List all groups for the current account (from X-Account-Id header)
// @Tags         groups
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Groups retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /groups [get]
func (h *GroupHandler) ListAllGroups(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.list_all")
	defer span.End()

	groups, err := h.groupService.ListAllGroups(ctx)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUPS_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    groups,
	})
}

// AddGroupToAccount associates an existing group with an account
// @Summary      Add group to account
// @Description  Associate an existing group with an account
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        request body object true "Add group request" SchemaExample({"groupId": "uuid"})
// @Success      200  {object}  map[string]interface{}  "Group added to account successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/groups/associate [post]
func (h *GroupHandler) AddGroupToAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.add_to_account")
	defer span.End()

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

	var req struct {
		GroupID string `json:"groupId"`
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

	groupID, err := uuid.Parse(req.GroupID)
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

	err = h.groupService.AddGroupToAccount(ctx, groupID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to add group to account", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_ADD_TO_ACCOUNT_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Group added to account successfully",
	})
}

// RemoveGroupFromAccount removes a group from an account (unlinks the association)
// @Summary      Remove group from account
// @Description  Remove a group from an account (unlink association)
// @Tags         groups
// @Accept       json
// @Produce      json
// @Param        id path string true "Account ID"
// @Param        groupId path string true "Group ID"
// @Success      200  {object}  map[string]interface{}  "Group removed from account successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /accounts/{id}/groups/{groupId} [delete]
func (h *GroupHandler) RemoveGroupFromAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "group.remove_from_account")
	defer span.End()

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

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["groupId"])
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

	err = h.groupService.RemoveGroupFromAccount(ctx, groupID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to remove group from account", zap.Error(err))

		statusCode := http.StatusInternalServerError
		if appErr, ok := err.(*domain.AppError); ok {
			switch appErr.Code {
			case domain.ErrCodeNotFound:
				statusCode = http.StatusNotFound
			case domain.ErrCodeValidation:
				statusCode = http.StatusBadRequest
			case domain.ErrCodeForbidden:
				statusCode = http.StatusForbidden
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "GROUP_REMOVE_FROM_ACCOUNT_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Group removed from account successfully",
	})
}
