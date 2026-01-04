package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/syncrules/backend/internal/domain"
)

// DecodeJSON decodes a JSON request body with strict security settings
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	// Limit body size to 1MB to prevent DoS
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // Prevent mass assignment

	if err := dec.Decode(dst); err != nil {
		if err.Error() == "http: request body too large" {
			return domain.NewAppError(domain.ErrCodeValidation, "Request body too large (max 1MB)")
		}
		return domain.NewAppError(domain.ErrCodeValidation, "Invalid request body").WithError(err)
	}

	return nil
}

// GetQueryString retrieves a query parameter and validates it against an allowed list
func GetQueryString(r *http.Request, key string, required bool, allowlist []string) (string, error) {
	val := r.URL.Query().Get(key)
	if val == "" {
		if required {
			return "", domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Missing required query parameter: %s", key))
		}
		return "", nil
	}

	if len(allowlist) > 0 {
		allowed := false
		for _, a := range allowlist {
			if val == a {
				allowed = true
				break
			}
		}
		if !allowed {
			return "", domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Invalid value for query parameter %s", key))
		}
	}

	return val, nil
}

// GetQueryInt retrieves an integer query parameter with range validation
func GetQueryInt(r *http.Request, key string, defaultVal int, min, max int) (int, error) {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return defaultVal, nil
	}

	val, err := strconv.Atoi(valStr)
	if err != nil {
		return 0, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Invalid integer for query parameter %s", key))
	}

	if val < min || val > max {
		return 0, domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Query parameter %s out of range [%d, %d]", key, min, max))
	}

	return val, nil
}

// WriteError writes a standardized error response
func WriteError(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError
	var resp interface{} = map[string]interface{}{
		"error": map[string]interface{}{
			"code":    "INTERNAL_ERROR",
			"message": "Internal server error",
		},
	}

	if appErr, ok := err.(*domain.AppError); ok {
		switch appErr.Code {
		case domain.ErrCodeValidation:
			statusCode = http.StatusBadRequest
		case domain.ErrCodeAuthRequired, domain.ErrCodeAuthInvalid:
			statusCode = http.StatusUnauthorized
		case domain.ErrCodeForbidden:
			statusCode = http.StatusForbidden
		case domain.ErrCodeNotFound:
			statusCode = http.StatusNotFound
		case domain.ErrCodeConflict:
			statusCode = http.StatusConflict
		}

		resp = map[string]interface{}{
			"error": map[string]interface{}{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}
