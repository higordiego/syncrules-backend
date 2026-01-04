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
	"github.com/syncrules/backend/internal/service"
)

// MCPKeyHandler handles MCP key requests
type MCPKeyHandler struct {
	mcpKeyService *service.MCPKeyService
	authService   *service.AuthService
}

// NewMCPKeyHandler creates a new MCP key handler
func NewMCPKeyHandler(mcpKeyService *service.MCPKeyService, authService *service.AuthService) *MCPKeyHandler {
	return &MCPKeyHandler{
		mcpKeyService: mcpKeyService,
		authService:   authService,
	}
}

// ListKeys lists MCP keys
// @Summary      List MCP keys
// @Description  List all MCP keys for the current account
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "MCP keys retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys [get]
func (h *MCPKeyHandler) ListKeys(w http.ResponseWriter, r *http.Request) {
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

	// List keys filtered by account
	keys, err := h.mcpKeyService.ListKeysWithAccessCheck(r.Context(), userID, accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    keys,
	})
}

// GetKey gets an MCP key by ID
// @Summary      Get MCP key by ID
// @Description  Retrieve an MCP key by its ID
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Param        id path string true "MCP Key ID"
// @Success      200  {object}  map[string]interface{}  "MCP key retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid key ID"
// @Failure      404  {object}  map[string]interface{}  "Key not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys/{id} [get]
func (h *MCPKeyHandler) GetKey(w http.ResponseWriter, r *http.Request) {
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
	keyID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid key ID", http.StatusBadRequest)
		return
	}

	// Get key with account access validation
	key, err := h.mcpKeyService.GetKeyWithAccessCheck(r.Context(), userID, keyID, accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    key,
	})
}

// CreateKey creates a new MCP key
// @Summary      Create MCP key
// @Description  Create a new MCP key
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateMCPKeyRequest true "MCP key creation request"
// @Success      201  {object}  map[string]interface{}  "MCP key created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys [post]
func (h *MCPKeyHandler) CreateKey(w http.ResponseWriter, r *http.Request) {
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

	var req dto.CreateMCPKeyRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		utils.WriteValidationError(w, err)
		return
	}

	// Parse scope (already validated by validator)
	scope := domain.MCPKeyScope(req.Scope)

	// AccountID always comes from header
	accountIDs := []uuid.UUID{accountID}

	// Parse project IDs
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

	var projectIDs []uuid.UUID
	for _, idStr := range req.ProjectIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue
		}
		projectIDs = append(projectIDs, id)
	}

	serviceReq := service.CreateKeyRequest{
		Name:        req.Name,
		Description: req.Description,
		Scope:       scope,
		AccountID:   &accountID, // Always from context (X-Account-Id header)
		AccountIDs:  accountIDs, // Always from context (X-Account-Id header)
		ProjectID:   projectID,
		ProjectIDs:  projectIDs,
	}

	key, err := h.mcpKeyService.CreateKey(r.Context(), userID, serviceReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "KEY_CREATE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    key,
	})
}

// UpdateKey updates an MCP key
// @Summary      Update MCP key
// @Description  Update an existing MCP key
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Param        id path string true "MCP Key ID"
// @Param        request body dto.UpdateMCPKeyRequest true "MCP key update request"
// @Success      200  {object}  map[string]interface{}  "MCP key updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys/{id} [put]
func (h *MCPKeyHandler) UpdateKey(w http.ResponseWriter, r *http.Request) {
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
	keyID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid key ID", http.StatusBadRequest)
		return
	}

	var req dto.UpdateMCPKeyRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		utils.WriteValidationError(w, err)
		return
	}

	// Parse scope (already validated by validator)
	var scope *domain.MCPKeyScope
	if req.Scope != "" {
		s := domain.MCPKeyScope(req.Scope) // Safe: already validated
		scope = &s
	}

	// Parse project IDs (already validated as UUIDs by validator)
	var projectIDs []uuid.UUID
	for _, idStr := range req.ProjectIDs {
		id, _ := uuid.Parse(idStr) // Safe: already validated
		projectIDs = append(projectIDs, id)
	}

	// Update key with account access validation
	key, err := h.mcpKeyService.UpdateKeyWithAccessCheck(r.Context(), userID, keyID, accountID, req.Name, req.Description, scope, projectIDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    key,
	})
}

// DeleteKey deletes an MCP key
// @Summary      Delete MCP key
// @Description  Delete an MCP key by ID
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Param        id path string true "MCP Key ID"
// @Success      200  {object}  map[string]interface{}  "MCP key deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid key ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys/{id} [delete]
func (h *MCPKeyHandler) DeleteKey(w http.ResponseWriter, r *http.Request) {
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
	keyID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid key ID", http.StatusBadRequest)
		return
	}

	// Delete key with account access validation
	if err := h.mcpKeyService.DeleteKeyWithAccessCheck(r.Context(), userID, keyID, accountID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "MCP key deleted successfully",
	})
}

// ValidateKey validates an MCP key
// @Summary      Validate MCP key
// @Description  Validate an MCP key
// @Tags         mcp-keys
// @Accept       json
// @Produce      json
// @Param        id path string true "MCP Key ID"
// @Success      200  {object}  map[string]interface{}  "Key validated successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid key ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /mcp-keys/{id}/validate [post]
func (h *MCPKeyHandler) ValidateKey(w http.ResponseWriter, r *http.Request) {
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
	keyID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid key ID", http.StatusBadRequest)
		return
	}

	// Validate key with account access validation
	valid, err := h.mcpKeyService.ValidateKeyWithAccessCheck(r.Context(), userID, keyID, accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"valid":   valid,
			"message": "Key is valid",
		},
	})
}
