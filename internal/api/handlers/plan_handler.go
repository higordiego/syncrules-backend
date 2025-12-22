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
func (h *PlanHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Stripe integration
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
