package domain

import (
	"time"

	"github.com/google/uuid"
)

// UsageStats represents usage statistics for a user
type UsageStats struct {
	UserID        uuid.UUID `json:"userId"`
	FilesUsed     int       `json:"filesUsed"`
	FilesLimit    int       `json:"filesLimit"`
	RequestsUsed  int       `json:"requestsUsed"`
	RequestsLimit int       `json:"requestsLimit"`
	StorageUsed   int64     `json:"storageUsed"`  // Bytes
	StorageLimit  int64     `json:"storageLimit"` // Bytes
	PeriodStart   time.Time `json:"periodStart"`
	PeriodEnd     time.Time `json:"periodEnd"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// IsUnlimited checks if a limit is unlimited (-1)
func IsUnlimited(limit int) bool {
	return limit == -1
}

// IsUnlimitedStorage checks if storage limit is unlimited (-1)
func IsUnlimitedStorage(limit int64) bool {
	return limit == -1
}

// PlanLimits holds the limits for each plan
type PlanLimits struct {
	Plan          Plan
	FilesLimit    int
	RequestsLimit int
	StorageLimit  int64 // Bytes
	Features      map[string]bool
}

// GetPlanLimits returns the limits for a plan
func GetPlanLimits(plan Plan) PlanLimits {
	switch plan {
	case PlanFreemium:
		return PlanLimits{
			Plan:          PlanFreemium,
			FilesLimit:    10,
			RequestsLimit: 100,
			StorageLimit:  50 * 1024 * 1024, // 50 MB
			Features: map[string]bool{
				"markdown_viewer": true,
				"markdown_editor": false,
				"versioning":      false,
				"sharing":         false,
				"api_access":      false,
			},
		}
	case PlanPro:
		return PlanLimits{
			Plan:          PlanPro,
			FilesLimit:    -1,                      // Unlimited
			RequestsLimit: -1,                      // Unlimited
			StorageLimit:  10 * 1024 * 1024 * 1024, // 10 GB
			Features: map[string]bool{
				"markdown_viewer": true,
				"markdown_editor": true,
				"versioning":      true,
				"sharing":         true,
				"api_access":      true,
			},
		}
	case PlanEnterprise:
		return PlanLimits{
			Plan:          PlanEnterprise,
			FilesLimit:    -1, // Unlimited
			RequestsLimit: -1, // Unlimited
			StorageLimit:  -1, // Unlimited
			Features: map[string]bool{
				"markdown_viewer": true,
				"markdown_editor": true,
				"versioning":      true,
				"sharing":         true,
				"api_access":      true,
				"sso":             true,
				"audit_logs":      true,
				"white_label":     true,
			},
		}
	default:
		return GetPlanLimits(PlanFreemium)
	}
}
