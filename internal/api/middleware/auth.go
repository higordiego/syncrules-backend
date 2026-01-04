package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// AuthMiddleware creates a middleware that validates JWT tokens
func AuthMiddleware(jwtSecret string, userRepo repository.UserRepository) func(http.Handler) http.Handler {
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
			authCtx, err := ValidateToken(r.Context(), token, jwtSecret, userRepo)
			if err != nil {
				writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token").WithError(err), http.StatusUnauthorized)
				return
			}

			// Add AuthContext to request context
			ctx := context.WithValue(r.Context(), domain.ContextKeyAuth, authCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Auth wraps a handler with authentication
func Auth(handler func(http.ResponseWriter, *http.Request), jwtSecret string, userRepo repository.UserRepository) http.HandlerFunc {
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
		authCtx, err := ValidateToken(r.Context(), token, jwtSecret, userRepo)
		if err != nil {
			writeError(w, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token").WithError(err), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), domain.ContextKeyAuth, authCtx)
		handler(w, r.WithContext(ctx))
	}
}

// ValidateToken validates a JWT token and returns the AuthContext
// If userRepo is provided, it validates that the user exists in the database
func ValidateToken(ctx context.Context, tokenString string, jwtSecret string, userRepo repository.UserRepository) (*domain.AuthContext, error) {
	token, err := jwt.ParseWithClaims(tokenString, &domain.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Unexpected signing method")
		}
		return []byte(jwtSecret), nil
	}, jwt.WithLeeway(5*time.Second)) // 5 seconds leeway for clock skew

	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token").WithError(err)
	}

	claims, ok := token.Claims.(*domain.JWTClaims)
	if !ok || !token.Valid {
		return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token claims")
	}

	// Legacy fallback: if sub is nil, check userId
	if claims.UserID == uuid.Nil {
		if claims.LegacyUserID != uuid.Nil {
			claims.UserID = claims.LegacyUserID
		} else {
			return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Token missing subject (sub)")
		}
	}

	// Validate that the user exists in the database if userRepo is provided
	if userRepo != nil {
		_, err = userRepo.GetByID(ctx, claims.UserID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "User not found or invalid").WithError(err)
		}
	}

	// AccountID is optional for bootstrapping (e.g. creating first account)
	var accountID uuid.UUID
	if claims.AccountID != "" {
		accountID, err = uuid.Parse(claims.AccountID)
		if err != nil {
			return nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid account_id format")
		}
	}

	return &domain.AuthContext{
		UserID:    claims.UserID,
		AccountID: accountID,
		Email:     claims.Email,
		Roles:     claims.Roles,
	}, nil
}

func writeError(w http.ResponseWriter, err *domain.AppError, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]interface{}{
			"code":    err.Code,
			"message": err.Message,
		},
	})
}
