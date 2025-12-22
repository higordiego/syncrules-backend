package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID        uuid.UUID  `json:"id"`
	Email     string     `json:"email"`
	Name      string     `json:"name"`
	Picture   string     `json:"picture"`
	Plan      Plan       `json:"plan"`
	GoogleID  string     `json:"-"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"-"`
}

// Plan represents a subscription plan
type Plan string

const (
	PlanFreemium   Plan = "freemium"
	PlanPro        Plan = "pro"
	PlanEnterprise Plan = "enterprise"
)

// IsValid checks if the plan is valid
func (p Plan) IsValid() bool {
	return p == PlanFreemium || p == PlanPro || p == PlanEnterprise
}

// GetDefaultPlan returns the default plan for new users
func GetDefaultPlan() Plan {
	return PlanFreemium
}
