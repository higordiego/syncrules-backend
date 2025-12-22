package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// ActivityHandler handles activity requests
type ActivityHandler struct {
	activityService *service.ActivityService
	authService     *service.AuthService
}

// NewActivityHandler creates a new activity handler
func NewActivityHandler(activityService *service.ActivityService, authService *service.AuthService) *ActivityHandler {
	return &ActivityHandler{
		activityService: activityService,
		authService:     authService,
	}
}

// ListActivities lists activities
func (h *ActivityHandler) ListActivities(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	var activityType *domain.ActivityType
	if typeStr := r.URL.Query().Get("type"); typeStr != "" {
		at := domain.ActivityType(typeStr)
		activityType = &at
	}

	activities, total, err := h.activityService.ListActivities(r.Context(), userID, activityType, page, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    activities,
		"pagination": map[string]interface{}{
			"total": total,
		},
	})
}

// GetStats gets usage statistics
func (h *ActivityHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	stats, err := h.activityService.GetStats(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    stats,
	})
}

// GetHistory gets request history
func (h *ActivityHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))

	history, err := h.activityService.GetRequestHistory(r.Context(), userID, days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    history,
	})
}
