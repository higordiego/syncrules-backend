package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/service"
)

// UsageHandler handles usage requests
type UsageHandler struct {
	usageService *service.UsageService
	authService  *service.AuthService
}

// NewUsageHandler creates a new usage handler
func NewUsageHandler(usageService *service.UsageService, authService *service.AuthService) *UsageHandler {
	return &UsageHandler{
		usageService: usageService,
		authService:  authService,
	}
}

// GetStats gets usage statistics
// @Summary      Get usage stats
// @Description  Get usage statistics for the current user
// @Tags         usage
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Usage stats retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /usage/stats [get]
func (h *UsageHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	stats, err := h.usageService.GetStats(r.Context(), userID)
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

// GetLimits gets plan limits
// @Summary      Get usage limits
// @Description  Get plan limits for the current user
// @Tags         usage
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Usage limits retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /usage/limits [get]
func (h *UsageHandler) GetLimits(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	limits, err := h.usageService.GetLimits(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"plan":   limits.Plan,
			"limits": limits,
		},
	})
}

// GetHistory gets usage history
// @Summary      Get usage history
// @Description  Get usage history for the current user
// @Tags         usage
// @Accept       json
// @Produce      json
// @Param        period query string false "Period (default: month)"
// @Success      200  {object}  map[string]interface{}  "Usage history retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /usage/history [get]
func (h *UsageHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "month"
	}

	history, err := h.usageService.GetHistory(r.Context(), userID, period)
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
