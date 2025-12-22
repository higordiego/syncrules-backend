package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// GoogleOAuth handles Google OAuth authentication
func (h *AuthHandler) GoogleOAuth(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "auth.google_oauth")
	defer span.End()

	var req service.GoogleOAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Warn("Invalid request body", zap.Error(err))

		// Return proper JSON error response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
			},
		})
		return
	}

	response, err := h.authService.AuthenticateWithGoogle(ctx, req.Code)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Google OAuth failed", zap.Error(err))

		// Return proper JSON error response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_GOOGLE_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("auth.user_id", response.User.ID.String()),
		attribute.String("auth.email", response.User.Email),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    response,
	})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_REQUIRED",
				"message": "Authorization header required",
			},
		})
		return
	}

	token := authHeader[len("Bearer "):]
	accessToken, refreshToken, err := h.authService.RefreshToken(r.Context(), token)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_INVALID",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]string{
			"token":        accessToken,
			"refreshToken": refreshToken,
		},
	})
}

// Logout handles logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: Invalidate refresh token
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	})
}

// GetMe gets the current authenticated user
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	user, err := h.authService.GetUserByID(r.Context(), userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    user,
	})
}
