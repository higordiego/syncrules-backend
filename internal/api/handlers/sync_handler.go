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
