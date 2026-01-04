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

// FolderPermissionHandler handles folder permission requests
type FolderPermissionHandler struct {
	permissionService *service.FolderPermissionService
}

// NewFolderPermissionHandler creates a new folder permission handler
func NewFolderPermissionHandler(permissionService *service.FolderPermissionService) *FolderPermissionHandler {
	return &FolderPermissionHandler{
		permissionService: permissionService,
	}
}

// ListPermissions lists all permissions for a folder
// @Summary      List folder permissions
// @Description  List all permissions for a folder
// @Tags         folder-permissions
// @Accept       json
// @Produce      json
// @Param        folderId path string true "Folder ID"
// @Success      200  {object}  map[string]interface{}  "Permissions retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid folder ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{folderId}/permissions [get]
func (h *FolderPermissionHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder_permission.list")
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
	folderID, err := uuid.Parse(vars["folderId"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid folder ID",
			},
		})
		return
	}

	// Validate folder belongs to account before listing permissions
	permissions, err := h.permissionService.GetPermissionsWithAccessCheck(ctx, folderID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to list folder permissions", zap.Error(err))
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

// CreatePermission creates a new folder permission
// @Summary      Create folder permission
// @Description  Create a new permission for a folder
// @Tags         folder-permissions
// @Accept       json
// @Produce      json
// @Param        folderId path string true "Folder ID"
// @Param        request body object true "Permission creation request" SchemaExample({"targetType": "user", "targetId": "uuid", "permissionType": "read"})
// @Success      201  {object}  map[string]interface{}  "Permission created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{folderId}/permissions [post]
func (h *FolderPermissionHandler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder_permission.create")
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

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["folderId"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_ID",
				"message": "Invalid folder ID",
			},
		})
		return
	}

	var req struct {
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

	serviceReq := service.CreateFolderPermissionRequest{
		FolderID:       folderID,
		TargetType:     domain.PermissionTargetType(req.TargetType),
		TargetID:       targetID,
		PermissionType: domain.PermissionType(req.PermissionType),
		GrantedBy:      userID,
	}

	// Validate folder belongs to account before creating permission
	permission, err := h.permissionService.CreatePermissionWithAccessCheck(ctx, serviceReq, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create folder permission", zap.Error(err))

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

// UpdatePermission updates a folder permission
func (h *FolderPermissionHandler) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder_permission.update")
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

	// Validate permission's folder belongs to account before updating
	permission, err := h.permissionService.UpdatePermissionWithAccessCheck(ctx, permissionID, domain.PermissionType(req.PermissionType), accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update folder permission", zap.Error(err))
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

// DeletePermission deletes a folder permission
// @Summary      Delete folder permission
// @Description  Delete a folder permission by ID
// @Tags         folder-permissions
// @Accept       json
// @Produce      json
// @Param        id path string true "Permission ID"
// @Success      200  {object}  map[string]interface{}  "Permission deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid permission ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folder-permissions/{id} [delete]
func (h *FolderPermissionHandler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder_permission.delete")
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

	// Validate permission's folder belongs to account before deleting
	if err := h.permissionService.DeletePermissionWithAccessCheck(ctx, permissionID, accountID); err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to delete folder permission", zap.Error(err))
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
