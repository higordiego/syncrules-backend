package middleware

import (
	"net/http"
	"strings"

	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// AuthMiddleware creates a middleware that validates JWT tokens
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Authorization header required"), http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid authorization header format"), http.StatusUnauthorized)
				return
			}

			token := parts[1]
			// Create a minimal config for token validation
			cfg := &config.Config{JWTSecret: jwtSecret}
			authService := service.NewAuthService(nil, cfg)
			userID, err := authService.ValidateToken(token)
			if err != nil {
				writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token"), http.StatusUnauthorized)
				return
			}

			// Add userID to context using type-safe key
			ctx := WithUserID(r.Context(), userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Auth wraps a handler with authentication
func Auth(handler func(http.ResponseWriter, *http.Request), jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Authorization header required"), http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid authorization header format"), http.StatusUnauthorized)
			return
		}

		token := parts[1]
		cfg := &config.Config{JWTSecret: jwtSecret}
		authService := service.NewAuthService(nil, cfg)
		userID, err := authService.ValidateToken(token)
		if err != nil {
			writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token"), http.StatusUnauthorized)
			return
		}

		ctx := WithUserID(r.Context(), userID)
		handler(w, r.WithContext(ctx))
	}
}

func writeError(w http.ResponseWriter, err *domain.AppError, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	// TODO: Write JSON error response
}
