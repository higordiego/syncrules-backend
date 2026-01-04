package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// PlanHandler handles plan requests
type PlanHandler struct {
	authService *service.AuthService
}

// NewPlanHandler creates a new plan handler
func NewPlanHandler(authService *service.AuthService) *PlanHandler {
	return &PlanHandler{authService: authService}
}

// ListPlans lists all available plans
// @Summary      List plans
// @Description  List all available subscription plans
// @Tags         plans
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Plans retrieved successfully"
// @Router       /plans [get]
func (h *PlanHandler) ListPlans(w http.ResponseWriter, r *http.Request) {
	plans := []map[string]interface{}{
		{
			"id":     "freemium",
			"name":   "Freemium",
			"price":  0,
			"limits": domain.GetPlanLimits(domain.PlanFreemium),
		},
		{
			"id":     "pro",
			"name":   "Pro",
			"price":  9.99,
			"limits": domain.GetPlanLimits(domain.PlanPro),
		},
		{
			"id":     "enterprise",
			"name":   "Enterprise",
			"price":  99.99,
			"limits": domain.GetPlanLimits(domain.PlanEnterprise),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    plans,
	})
}

// GetPlan gets plan details
// @Summary      Get plan by ID
// @Description  Get details of a specific plan
// @Tags         plans
// @Accept       json
// @Produce      json
// @Param        id path string true "Plan ID (freemium, pro, enterprise)"
// @Success      200  {object}  map[string]interface{}  "Plan retrieved successfully"
// @Failure      404  {object}  map[string]interface{}  "Plan not found"
// @Router       /plans/{id} [get]
func (h *PlanHandler) GetPlan(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	planID := vars["id"]

	var plan map[string]interface{}
	switch planID {
	case "freemium":
		plan = map[string]interface{}{
			"id":     "freemium",
			"name":   "Freemium",
			"price":  0,
			"limits": domain.GetPlanLimits(domain.PlanFreemium),
		}
	case "pro":
		plan = map[string]interface{}{
			"id":     "pro",
			"name":   "Pro",
			"price":  9.99,
			"limits": domain.GetPlanLimits(domain.PlanPro),
		}
	case "enterprise":
		plan = map[string]interface{}{
			"id":     "enterprise",
			"name":   "Enterprise",
			"price":  99.99,
			"limits": domain.GetPlanLimits(domain.PlanEnterprise),
		}
	default:
		http.Error(w, "Plan not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    plan,
	})
}

// Subscribe subscribes to a plan
// @Summary      Subscribe to plan
// @Description  Subscribe to a plan (Stripe integration - not implemented)
// @Tags         plans
// @Accept       json
// @Produce      json
// @Param        id path string true "Plan ID"
// @Success      501  {object}  map[string]interface{}  "Not implemented"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /plans/{id}/subscribe [post]
func (h *PlanHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Stripe integration
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
