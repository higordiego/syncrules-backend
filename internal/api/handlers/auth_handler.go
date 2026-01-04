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
// @Summary      Authenticate with Google OAuth
// @Description  Authenticate user using Google OAuth code and return JWT tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body service.GoogleOAuthRequest true "Google OAuth request"
// @Success      200  {object}  map[string]interface{}  "Authentication successful"
// @Failure      400  {object}  map[string]interface{}  "Invalid request"
// @Failure      401  {object}  map[string]interface{}  "Authentication failed"
// @Router       /auth/google [post]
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

	// Validate code is provided
	if req.Code == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "INVALID_REQUEST",
				"message": "Authorization code is required",
			},
		})
		return
	}

	response, err := h.authService.AuthenticateWithGoogle(ctx, req.Code, req.RedirectURI)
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
// @Summary      Refresh JWT token
// @Description  Refresh access token using refresh token from Authorization header
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer {refresh_token}"
// @Success      200  {object}  map[string]interface{}  "Token refreshed successfully"
// @Failure      401  {object}  map[string]interface{}  "Invalid or expired refresh token"
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "auth.refresh_token")
	defer span.End()

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		observability.Logger.Warn("Refresh token request without Authorization header")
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

	// Extract token from "Bearer <token>" format
	const bearerPrefix = "Bearer "
	if len(authHeader) < len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		observability.Logger.Warn("Invalid Authorization header format", zap.String("header", authHeader))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_INVALID",
				"message": "Authorization header must be in format 'Bearer <token>'",
			},
		})
		return
	}

	token := authHeader[len(bearerPrefix):]
	if token == "" {
		observability.Logger.Warn("Empty token in Authorization header")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_INVALID",
				"message": "Token is required",
			},
		})
		return
	}

	accessToken, refreshToken, err := h.authService.RefreshToken(ctx, token)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Refresh token failed", zap.Error(err))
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
// @Summary      Logout user
// @Description  Logout current user session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Logged out successfully"
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: Invalidate refresh token
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	})
}

// GetMe gets the current authenticated user
// @Summary      Get current user
// @Description  Get information about the currently authenticated user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer {token}"
// @Success      200  {object}  map[string]interface{}  "User information"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Security     BearerAuth
// @Router       /auth/me [get]
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	user, err := h.authService.GetUserByID(r.Context(), userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "AUTH_REQUIRED",
				"message": "User session is invalid or user was deleted",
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
