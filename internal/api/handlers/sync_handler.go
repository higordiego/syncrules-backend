package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// SyncHandler handles sync requests
type SyncHandler struct {
	syncService *service.SyncService
	authService *service.AuthService
}

// NewSyncHandler creates a new sync handler
func NewSyncHandler(syncService *service.SyncService, authService *service.AuthService) *SyncHandler {
	return &SyncHandler{
		syncService: syncService,
		authService: authService,
	}
}

// GetSettings gets MCP settings
// @Summary      Get sync settings
// @Description  Get sync settings for the current user
// @Tags         sync
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Settings retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/settings [get]
func (h *SyncHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	settings, err := h.syncService.GetSettings(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    settings,
	})
}

// UpdateSettings updates MCP settings
// @Summary      Update sync settings
// @Description  Update sync settings for the current user
// @Tags         sync
// @Accept       json
// @Produce      json
// @Param        request body object true "Settings update request" SchemaExample({"serverUrl": "https://example.com"})
// @Success      200  {object}  map[string]interface{}  "Settings updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/settings [put]
func (h *SyncHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		ServerURL string `json:"serverUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	settings, err := h.syncService.UpdateSettings(r.Context(), userID, req.ServerURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    settings,
	})
}

// ListIDEConnections lists IDE connections
// @Summary      List IDE connections
// @Description  List all IDE connections for the current user
// @Tags         sync
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "IDE connections retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/ide-connections [get]
func (h *SyncHandler) ListIDEConnections(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	connections, err := h.syncService.ListIDEConnections(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    connections,
	})
}

// CreateIDEConnection creates an IDE connection
// @Summary      Create IDE connection
// @Description  Create a new IDE connection
// @Tags         sync
// @Accept       json
// @Produce      json
// @Param        request body domain.IDEConnection true "IDE connection creation request"
// @Success      201  {object}  map[string]interface{}  "IDE connection created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/ide-connections [post]
func (h *SyncHandler) CreateIDEConnection(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	var conn domain.IDEConnection
	if err := json.NewDecoder(r.Body).Decode(&conn); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.syncService.CreateIDEConnection(r.Context(), userID, &conn); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    conn,
	})
}

// UpdateIDEConnection updates an IDE connection
// @Summary      Update IDE connection
// @Description  Update an existing IDE connection
// @Tags         sync
// @Accept       json
// @Produce      json
// @Param        id path string true "IDE Connection ID"
// @Param        request body domain.IDEConnection true "IDE connection update request"
// @Success      200  {object}  map[string]interface{}  "IDE connection updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/ide-connections/{id} [put]
func (h *SyncHandler) UpdateIDEConnection(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	connID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid connection ID", http.StatusBadRequest)
		return
	}

	var updates domain.IDEConnection
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.syncService.UpdateIDEConnection(r.Context(), userID, connID, &updates); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "IDE connection updated",
	})
}

// DeleteIDEConnection deletes an IDE connection
// @Summary      Delete IDE connection
// @Description  Delete an IDE connection by ID
// @Tags         sync
// @Accept       json
// @Produce      json
// @Param        id path string true "IDE Connection ID"
// @Success      200  {object}  map[string]interface{}  "IDE connection deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid connection ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/ide-connections/{id} [delete]
func (h *SyncHandler) DeleteIDEConnection(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	connID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid connection ID", http.StatusBadRequest)
		return
	}

	if err := h.syncService.DeleteIDEConnection(r.Context(), userID, connID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "IDE connection deleted",
	})
}

// TriggerSync triggers a manual sync
// @Summary      Trigger sync
// @Description  Trigger a manual sync operation
// @Tags         sync
// @Accept       json
// @Produce      json
// @Param        request body object false "Sync trigger request" SchemaExample({"ideId": "vscode"})
// @Success      200  {object}  map[string]interface{}  "Sync triggered successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /sync/sync [post]
func (h *SyncHandler) TriggerSync(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	var req struct {
		IDEID *domain.IDEID `json:"ideId"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	documentsSynced, err := h.syncService.TriggerSync(r.Context(), userID, req.IDEID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"synced":          true,
			"documentsSynced": documentsSynced,
		},
	})
}
