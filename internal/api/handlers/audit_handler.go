package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
	"github.com/syncrules/backend/internal/service"
)

// AuditHandler handles audit log requests
type AuditHandler struct {
	auditService *service.AuditService
	authService  *service.AuthService
}

// NewAuditHandler creates a new audit handler
func NewAuditHandler(auditService *service.AuditService, authService *service.AuthService) *AuditHandler {
	return &AuditHandler{
		auditService: auditService,
		authService:  authService,
	}
}

// GetAuditLogs retrieves audit logs with filters
func (h *AuditHandler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	// Parse query parameters
	filters := &repository.AuditLogFilters{}

	// User filter (users can only see their own logs unless admin)
	if userIDStr := r.URL.Query().Get("userId"); userIDStr != "" {
		if id, err := uuid.Parse(userIDStr); err == nil {
			filters.UserID = &id
		}
	} else {
		// Default to current user's logs
		filters.UserID = &userID
	}

	if actionStr := r.URL.Query().Get("action"); actionStr != "" {
		action := domain.AuditAction(actionStr)
		filters.Action = &action
	}

	if resourceTypeStr := r.URL.Query().Get("resourceType"); resourceTypeStr != "" {
		resourceType := domain.ResourceType(resourceTypeStr)
		filters.ResourceType = &resourceType
	}

	if resourceIDStr := r.URL.Query().Get("resourceId"); resourceIDStr != "" {
		if id, err := uuid.Parse(resourceIDStr); err == nil {
			filters.ResourceID = &id
		}
	}

	if startDateStr := r.URL.Query().Get("startDate"); startDateStr != "" {
		if t, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			filters.StartDate = &t
		}
	}

	if endDateStr := r.URL.Query().Get("endDate"); endDateStr != "" {
		if t, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			filters.EndDate = &t
		}
	}

	if ipAddress := r.URL.Query().Get("ipAddress"); ipAddress != "" {
		filters.IPAddress = &ipAddress
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	filters.Limit = limit
	filters.Offset = offset

	logs, total, err := h.auditService.GetAuditLogs(r.Context(), filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
		"pagination": map[string]interface{}{
			"total":  total,
			"limit":  limit,
			"offset": offset,
		},
	})
}

// GetAuditLog gets a single audit log by ID
func (h *AuditHandler) GetAuditLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid audit log ID", http.StatusBadRequest)
		return
	}

	// TODO: Implement get by ID using service
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// GetAuditLogsByUser gets audit logs for a specific user
func (h *AuditHandler) GetAuditLogsByUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)

	targetUserID, err := uuid.Parse(vars["userId"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Users can only see their own audit logs (unless admin)
	if targetUserID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	logs, err := h.auditService.GetAuditLogsByUser(r.Context(), targetUserID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
	})
}

// GetAuditLogsByResource gets audit logs for a specific resource
func (h *AuditHandler) GetAuditLogsByResource(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	resourceType := domain.ResourceType(vars["resourceType"])
	resourceID, err := uuid.Parse(vars["resourceId"])
	if err != nil {
		http.Error(w, "Invalid resource ID", http.StatusBadRequest)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	logs, err := h.auditService.GetAuditLogsByResource(r.Context(), resourceType, resourceID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
	})
}

// GetAuditLogsByAction gets audit logs for a specific action
func (h *AuditHandler) GetAuditLogsByAction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	action := domain.AuditAction(vars["action"])

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	logs, err := h.auditService.GetAuditLogsByAction(r.Context(), action, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
	})
}
