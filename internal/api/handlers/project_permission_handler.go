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
	"go.uber.org/zap"
)

// ProjectPermissionHandler handles project permission requests
type ProjectPermissionHandler struct {
	permissionService *service.ProjectPermissionService
}

// NewProjectPermissionHandler creates a new project permission handler
func NewProjectPermissionHandler(permissionService *service.ProjectPermissionService) *ProjectPermissionHandler {
	return &ProjectPermissionHandler{
		permissionService: permissionService,
	}
}

// ListPermissions lists all permissions for a project
// @Summary      List project permissions
// @Description  List all permissions for a project
// @Tags         project-permissions
// @Accept       json
// @Produce      json
// @Param        projectId query string true "Project ID"
// @Success      200  {object}  map[string]interface{}  "Permissions retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /project-permissions [get]
func (h *ProjectPermissionHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project_permission.list")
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
	if projectIDStr == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "MISSING_PROJECT_ID",
				"message": "projectId query parameter is required",
			},
		})
		return
	}

	projectID, err := uuid.Parse(projectIDStr)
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

	// Validate project belongs to account before listing permissions
	permissions, err := h.permissionService.ListPermissionsWithAccessCheck(ctx, projectID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to list permissions", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "PERMISSION_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    permissions,
	})
}

// CreatePermission creates a new project permission
// @Summary      Create project permission
// @Description  Create a new permission for a project
// @Tags         project-permissions
// @Accept       json
// @Produce      json
// @Param        request body object true "Permission creation request" SchemaExample({"projectId": "uuid", "targetType": "user", "targetId": "uuid", "permissionType": "read"})
// @Success      201  {object}  map[string]interface{}  "Permission created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /project-permissions [post]
func (h *ProjectPermissionHandler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project_permission.create")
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

	var req struct {
		ProjectID      string `json:"projectId"`
		TargetType     string `json:"targetType"`
		TargetID       string `json:"targetId"`
		PermissionType string `json:"permissionType"`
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

	projectID, err := uuid.Parse(req.ProjectID)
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

	targetID, err := uuid.Parse(req.TargetID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_TARGET_ID",
				"message": "Invalid target ID",
			},
		})
		return
	}

	serviceReq := service.CreatePermissionRequest{
		ProjectID:      projectID,
		TargetType:     domain.PermissionTargetType(req.TargetType),
		TargetID:       targetID,
		PermissionType: domain.PermissionType(req.PermissionType),
		GrantedBy:      userID,
	}

	// Validate project belongs to account before creating permission
	permission, err := h.permissionService.CreatePermissionWithAccessCheck(ctx, serviceReq, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create permission", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "PERMISSION_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    permission,
	})
}

// UpdatePermission updates a project permission
// @Summary      Update project permission
// @Description  Update an existing project permission
// @Tags         project-permissions
// @Accept       json
// @Produce      json
// @Param        id path string true "Permission ID"
// @Param        request body object true "Permission update request" SchemaExample({"permissionType": "write"})
// @Success      200  {object}  map[string]interface{}  "Permission updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /project-permissions/{id} [put]
func (h *ProjectPermissionHandler) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project_permission.update")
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
	permissionID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid permission ID",
			},
		})
		return
	}

	var req struct {
		PermissionType string `json:"permissionType"`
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

	// Validate permission's project belongs to account before updating
	permission, err := h.permissionService.UpdatePermissionWithAccessCheck(ctx, permissionID, domain.PermissionType(req.PermissionType), accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update permission", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "PERMISSION_UPDATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    permission,
	})
}

// DeletePermission deletes a project permission
// @Summary      Delete project permission
// @Description  Delete a project permission by ID
// @Tags         project-permissions
// @Accept       json
// @Produce      json
// @Param        id path string true "Permission ID"
// @Success      200  {object}  map[string]interface{}  "Permission deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid permission ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /project-permissions/{id} [delete]
func (h *ProjectPermissionHandler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project_permission.delete")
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
	permissionID, err := uuid.Parse(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid permission ID",
			},
		})
		return
	}

	// Validate permission's project belongs to account before deleting
	if err := h.permissionService.DeletePermissionWithAccessCheck(ctx, permissionID, accountID); err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to delete permission", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "PERMISSION_DELETE_FAILED",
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

// ToggleInheritPermissions toggles the inherit permissions flag for a project
// @Summary      Toggle inherit permissions
// @Description  Toggle the inherit permissions flag for a project
// @Tags         project-permissions
// @Accept       json
// @Produce      json
// @Param        request body object true "Toggle request" SchemaExample({"projectId": "uuid", "enabled": true})
// @Success      200  {object}  map[string]interface{}  "Inherit permissions toggled successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /project-permissions/toggle-inherit [post]
func (h *ProjectPermissionHandler) ToggleInheritPermissions(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project_permission.toggle_inherit")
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
		ProjectID string `json:"projectId"`
		Enabled   bool   `json:"enabled"`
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

	projectID, err := uuid.Parse(req.ProjectID)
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

	serviceReq := service.ToggleInheritPermissionsRequest{
		ProjectID: projectID,
		Enabled:   req.Enabled,
	}

	// Validate project belongs to account before toggling inherit permissions
	project, err := h.permissionService.ToggleInheritPermissionsWithAccessCheck(ctx, serviceReq, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to toggle inherit permissions", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "TOGGLE_INHERIT_PERMISSIONS_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    project,
	})
}
