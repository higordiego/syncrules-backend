package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.uber.org/zap"
)

// RuleHandler handles rule requests
type RuleHandler struct {
	ruleService *service.RuleService
}

// NewRuleHandler creates a new rule handler
func NewRuleHandler(ruleService *service.RuleService) *RuleHandler {
	return &RuleHandler{
		ruleService: ruleService,
	}
}

// ListRules lists rules by account, project, or folder
// AccountID comes from context (X-Account-Id header)
// ProjectID and FolderID are optional query params for filtering
// @Summary      List rules
// @Description  List rules by account, project, or folder (filter by query params)
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        projectId query string false "Project ID for filtering"
// @Param        folderId query string false "Folder ID for filtering"
// @Success      200  {object}  map[string]interface{}  "Rules retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules [get]
func (h *RuleHandler) ListRules(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.list")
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

	projectIDStr := r.URL.Query().Get("projectId")
	folderIDStr := r.URL.Query().Get("folderId")

	var projectID, folderID *uuid.UUID

	if folderIDStr != "" {
		id, err := uuid.Parse(folderIDStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_FOLDER_ID",
					"message": "Invalid folder ID",
				},
			})
			return
		}
		folderID = &id
	} else if projectIDStr != "" {
		id, err := uuid.Parse(projectIDStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PROJECT_ID",
					"message": "Invalid project ID",
				},
			})
			return
		}
		projectID = &id
	}

	// Use accountID from context, validate project/folder belongs to account
	rules, err := h.ruleService.ListRulesWithAccessCheck(ctx, &accountID, projectID, folderID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to list rules", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rules,
	})
}

// CreateRule creates a new rule
// @Summary      Create rule
// @Description  Create a new rule (can be account-level, project-level, or folder-level)
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        request body object true "Rule creation request" SchemaExample({"name": "My Rule", "path": "/path", "content": "rule content", "projectId": "uuid", "folderId": "uuid"})
// @Success      201  {object}  map[string]interface{}  "Rule created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules [post]
func (h *RuleHandler) CreateRule(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.create")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		ProjectID *string `json:"projectId"` // Optional - if not provided, creates account-level rule
		FolderID  *string `json:"folderId"`  // Optional - if not provided, creates root-level rule
		Name      string  `json:"name"`
		Path      string  `json:"path"`
		Content   string  `json:"content"`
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

	var folderID *uuid.UUID
	if req.FolderID != nil && *req.FolderID != "" {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_FOLDER_ID",
					"message": "Invalid folder ID",
				},
			})
			return
		}
		folderID = &id
	}

	var projectID *uuid.UUID
	if req.ProjectID != nil && *req.ProjectID != "" {
		id, err := uuid.Parse(*req.ProjectID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PROJECT_ID",
					"message": "Invalid project ID",
				},
			})
			return
		}
		projectID = &id
	}

	// Pass accountID from context and let service determine AccountID/ProjectID based on folder/project
	// The service will:
	// - If folderId is provided: determine scope from folder (project or account)
	// - If projectId is provided (without folderId): get project's accountID
	// - Otherwise: use accountID from context
	serviceReq := service.CreateRuleRequest{
		AccountID: &accountID, // From context for validation
		ProjectID: projectID,  // Optional from body
		FolderID:  folderID,   // Optional from body
		Name:      req.Name,
		Path:      req.Path,
		Content:   req.Content,
		CreatedBy: userID,
	}

	rule, err := h.ruleService.CreateRule(ctx, serviceReq)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create rule", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

// GetRule gets a rule by ID
// @Summary      Get rule by ID
// @Description  Retrieve a rule by its ID
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        id path string true "Rule ID"
// @Success      200  {object}  map[string]interface{}  "Rule retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid rule ID"
// @Failure      404  {object}  map[string]interface{}  "Rule not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules/{id} [get]
func (h *RuleHandler) GetRule(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.get")
	defer span.End()

	vars := mux.Vars(r)
	ruleID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid rule ID",
			},
		})
		return
	}

	rule, err := h.ruleService.GetRuleByID(ctx, ruleID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

// UpdateRule updates a rule
// @Summary      Update rule
// @Description  Update an existing rule
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        id path string true "Rule ID"
// @Param        request body service.UpdateRuleRequest true "Rule update request"
// @Success      200  {object}  map[string]interface{}  "Rule updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules/{id} [put]
func (h *RuleHandler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.update")
	defer span.End()

	vars := mux.Vars(r)
	ruleID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid rule ID",
			},
		})
		return
	}

	var req service.UpdateRuleRequest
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

	userID := middleware.GetUserIDFromRequest(r)
	rule, err := h.ruleService.UpdateRule(ctx, ruleID, userID, req)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update rule", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_UPDATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

// DeleteRule deletes a rule
// @Summary      Delete rule
// @Description  Delete a rule by ID
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        id path string true "Rule ID"
// @Success      200  {object}  map[string]interface{}  "Rule deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid rule ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules/{id} [delete]
func (h *RuleHandler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.delete")
	defer span.End()

	vars := mux.Vars(r)
	ruleID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid rule ID",
			},
		})
		return
	}

	userID := middleware.GetUserIDFromRequest(r)
	if err := h.ruleService.DeleteRule(ctx, ruleID, userID); err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to delete rule", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_DELETE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

// MoveRule moves a rule to another folder
// @Summary      Move rule
// @Description  Move a rule to another folder or update display order
// @Tags         rules
// @Accept       json
// @Produce      json
// @Param        id path string true "Rule ID"
// @Param        request body object true "Move rule request" SchemaExample({"folderId": "uuid", "displayOrder": 0})
// @Success      200  {object}  map[string]interface{}  "Rule moved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /rules/{id}/move [post]
func (h *RuleHandler) MoveRule(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "rule.move")
	defer span.End()

	vars := mux.Vars(r)
	ruleID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid rule ID",
			},
		})
		return
	}

	var req struct {
		FolderID     *string `json:"folderId"`
		DisplayOrder int     `json:"displayOrder"`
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

	var folderID *uuid.UUID
	if req.FolderID != nil && *req.FolderID != "" {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_FOLDER_ID",
					"message": "Invalid folder ID",
				},
			})
			return
		}
		folderID = &id
	}

	userID := middleware.GetUserIDFromRequest(r)
	if err := h.ruleService.MoveRule(ctx, ruleID, folderID, req.DisplayOrder, userID); err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to move rule", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "RULE_MOVE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
