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

// FolderHandler handles folder requests
type FolderHandler struct {
	folderService *service.FolderService
}

// NewFolderHandler creates a new folder handler
func NewFolderHandler(folderService *service.FolderService) *FolderHandler {
	return &FolderHandler{
		folderService: folderService,
	}
}

// ListFolders lists folders by account or project
// AccountID comes from context (X-Account-Id header)
// ProjectID is optional query param for filtering by project
// @Summary      List folders
// @Description  List folders by account or filter by project ID
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        projectId query string false "Project ID for filtering"
// @Success      200  {object}  map[string]interface{}  "Folders retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders [get]
func (h *FolderHandler) ListFolders(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.list")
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

	var folders []*domain.Folder
	if projectIDStr != "" {
		projectID, parseErr := uuid.Parse(projectIDStr)
		if parseErr != nil {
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
		// Validate project belongs to account and user has access
		folders, err = h.folderService.GetFoldersByProjectIDWithAccessCheck(ctx, projectID, accountID)
	} else {
		// List folders for account (already validated by middleware)
		folders, err = h.folderService.GetFoldersByAccountID(ctx, accountID)
	}

	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    folders,
	})
}

// GetFolder gets a folder by ID
// @Summary      Get folder by ID
// @Description  Retrieve a folder by its ID
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Success      200  {object}  map[string]interface{}  "Folder retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid folder ID"
// @Failure      404  {object}  map[string]interface{}  "Folder not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id} [get]
func (h *FolderHandler) GetFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.get")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	// Get folder with access check (validates folder belongs to account)
	folder, err := h.folderService.GetFolderByIDWithAccessCheck(ctx, folderID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    folder,
	})
}

// CreateFolder creates a new folder
// @Summary      Create folder
// @Description  Create a new folder (can be account-level or project-level)
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        request body object true "Folder creation request" SchemaExample({"name": "My Folder", "path": "/path/to/folder", "projectId": "uuid", "inheritPermissions": true})
// @Success      201  {object}  map[string]interface{}  "Folder created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders [post]
func (h *FolderHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.create")
	defer span.End()

	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		ProjectID          *string `json:"projectId"`      // Optional - if not provided, creates account-level folder
		ParentFolderID     *string `json:"parentFolderId"` // Optional - if provided, creates subfolder
		Name               string  `json:"name"`
		Path               string  `json:"path"`
		InheritPermissions bool    `json:"inheritPermissions"`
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

	var projectID *uuid.UUID
	if req.ProjectID != nil {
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

	var parentFolderID *uuid.UUID
	if req.ParentFolderID != nil {
		id, err := uuid.Parse(*req.ParentFolderID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PARENT_FOLDER_ID",
					"message": "Invalid parent folder ID",
				},
			})
			return
		}
		parentFolderID = &id
	}

	folder, err := h.folderService.CreateFolder(ctx, service.CreateFolderRequest{
		AccountID:          &accountID,
		ProjectID:          projectID,
		ParentFolderID:     parentFolderID,
		Name:               req.Name,
		Path:               req.Path,
		InheritPermissions: req.InheritPermissions,
		CreatedBy:          userID,
	})

	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create folder", zap.Error(err))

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
				"code":    "FOLDER_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    folder,
	})
}

// SyncFolderFromAccount syncs a folder from account to project
func (h *FolderHandler) SyncFolderFromAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.sync")
	defer span.End()

	vars := mux.Vars(r)
	accountFolderID, err := uuid.Parse(vars["id"])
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
		ProjectID string `json:"projectId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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

	// Validate project belongs to account before syncing
	folder, err := h.folderService.SyncFolderFromAccountWithAccessCheck(ctx, accountFolderID, projectID, accountID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_SYNC_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    folder,
	})
}

// DetachFolder detaches a synced folder
func (h *FolderHandler) DetachFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.detach")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	userID := middleware.GetUserIDFromRequest(r)

	if err := h.folderService.DetachFolder(ctx, folderID, userID); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_DETACH_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Folder detached successfully",
	})
}

// ReSyncFolder re-syncs a detached folder
func (h *FolderHandler) ReSyncFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.resync")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	userID := middleware.GetUserIDFromRequest(r)

	if err := h.folderService.ReSyncFolder(ctx, folderID, userID); err != nil {
		observability.RecordSpanError(ctx, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_RESYNC_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Folder re-synced successfully",
	})
}

// MoveFolder moves a folder
// @Summary      Move folder
// @Description  Move a folder to a different parent or update display order
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Param        request body object true "Move folder request" SchemaExample({"parentFolderId": "uuid", "displayOrder": 0})
// @Success      200  {object}  map[string]interface{}  "Folder moved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id}/move [post]
func (h *FolderHandler) MoveFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.move")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		ParentFolderID *string `json:"parentFolderId"`
		DisplayOrder   int     `json:"displayOrder"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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

	var parentID *uuid.UUID
	if req.ParentFolderID != nil {
		id, err := uuid.Parse(*req.ParentFolderID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PARENT_ID",
					"message": "Invalid parent folder ID",
				},
			})
			return
		}
		parentID = &id
	}

	if err := h.folderService.MoveFolder(ctx, folderID, parentID, req.DisplayOrder, userID); err != nil {
		observability.RecordSpanError(ctx, err)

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
				"code":    "FOLDER_MOVE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Folder moved successfully",
	})
}

// DeleteFolder deletes a folder
// @Summary      Delete folder
// @Description  Delete a folder by ID
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Success      200  {object}  map[string]interface{}  "Folder deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid folder ID"
// @Failure      404  {object}  map[string]interface{}  "Folder not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id} [delete]
func (h *FolderHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.delete")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	userID := middleware.GetUserIDFromRequest(r)

	if err := h.folderService.DeleteFolder(ctx, folderID, userID); err != nil {
		observability.RecordSpanError(ctx, err)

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
				"code":    "FOLDER_DELETE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Folder deleted successfully",
	})
}

// ShareFolder shares a folder with specific projects
// @Summary      Share folder with projects
// @Description  Share a folder with one or more projects
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Param        request body object true "Share folder request" SchemaExample({"projectIds": ["uuid1", "uuid2"]})
// @Success      200  {object}  map[string]interface{}  "Folder shared successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id}/share [post]
func (h *FolderHandler) ShareFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.share")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	// Parse request body
	var req struct {
		ProjectIDs []string `json:"projectIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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

	// Parse project IDs
	projectIDs := make([]uuid.UUID, 0, len(req.ProjectIDs))
	for _, idStr := range req.ProjectIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_PROJECT_ID",
					"message": "Invalid project ID: " + idStr,
				},
			})
			return
		}
		projectIDs = append(projectIDs, id)
	}

	// Get user ID from context
	userID := middleware.GetUserIDFromRequest(r)
	if userID == uuid.Nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "UNAUTHORIZED",
				"message": "User not authenticated",
			},
		})
		return
	}

	// Share folder
	err = h.folderService.ShareFolderWithProjects(ctx, folderID, projectIDs, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to share folder",
			zap.String("folderID", folderID.String()),
			zap.String("userID", userID.String()),
			zap.Int("projectCount", len(projectIDs)),
			zap.Error(err),
		)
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
				"code":    "FOLDER_SHARE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Folder shared successfully",
	})
}

// UnshareFolder removes sharing of a folder with a specific project
// @Summary      Unshare folder from project
// @Description  Remove sharing of a folder with a specific project
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Param        projectId path string true "Project ID"
// @Success      204  "Folder unshared successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id}/share/{projectId} [delete]
func (h *FolderHandler) UnshareFolder(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.unshare")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	projectID, err := uuid.Parse(vars["projectId"])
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

	// Get user ID from context
	userID := middleware.GetUserIDFromRequest(r)
	if userID == uuid.Nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "UNAUTHORIZED",
				"message": "User not authenticated",
			},
		})
		return
	}

	// Unshare folder
	err = h.folderService.UnshareFolderFromProject(ctx, folderID, projectID, userID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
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
				"code":    "FOLDER_UNSHARE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetSharedProjects returns all projects that have access to a folder
// @Summary      Get shared projects
// @Description  Get all projects that have access to a folder
// @Tags         folders
// @Accept       json
// @Produce      json
// @Param        id path string true "Folder ID"
// @Success      200  {object}  map[string]interface{}  "Shared projects retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid folder ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /folders/{id}/shared-projects [get]
func (h *FolderHandler) GetSharedProjects(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.getSharedProjects")
	defer span.End()

	vars := mux.Vars(r)
	folderID, err := uuid.Parse(vars["id"])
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

	// Get account ID from context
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

	// Validate folder belongs to account
	folder, err := h.folderService.GetFolderByIDWithAccessCheck(ctx, folderID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to get folder for shared projects",
			zap.String("folderID", folderID.String()),
			zap.String("accountID", accountID.String()),
			zap.Error(err),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "FOLDER_NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	// Only account-level folders can be shared
	if !folder.IsAccountLevel() {
		observability.Logger.Warn("Attempted to get shared projects for non-account-level folder",
			zap.String("folderID", folderID.String()),
			zap.String("accountID", accountID.String()),
			zap.Bool("hasAccountID", folder.AccountID != nil),
			zap.Bool("hasProjectID", folder.ProjectID != nil),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "VALIDATION_ERROR",
				"message": "Only account-level folders can be shared",
			},
		})
		return
	}

	// Get shared projects
	observability.Logger.Info("Getting shared projects",
		zap.String("folderID", folderID.String()),
		zap.String("accountID", accountID.String()),
		zap.String("folderAccountID", folder.AccountID.String()),
	)
	projectIDs, err := h.folderService.GetSharedProjects(ctx, folderID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to get shared projects",
			zap.String("folderID", folderID.String()),
			zap.String("accountID", accountID.String()),
			zap.String("folderAccountID", func() string {
				if folder.AccountID != nil {
					return folder.AccountID.String()
				}
				return "nil"
			}()),
			zap.Error(err),
		)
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
				"code":    "FOLDER_GET_SHARED_PROJECTS_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	// Convert UUIDs to strings
	projectIDStrings := make([]string, len(projectIDs))
	for i, id := range projectIDs {
		projectIDStrings[i] = id.String()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    projectIDStrings,
	})
}

// GetAvailableFolders returns account-level folders shared with a specific project
func (h *FolderHandler) GetAvailableFolders(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "folder.available")
	defer span.End()

	// Get account ID from context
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

	// Get project ID from query parameter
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

	// Get available folders
	folders, err := h.folderService.GetAvailableFoldersForProject(ctx, accountID, projectID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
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
				"code":    "FOLDER_LIST_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    folders,
	})
}
