package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// ContextKey is a custom type for context keys to avoid collisions
type ContextKey string

const (
	// UserIDKey is the context key for user ID
	UserIDKey ContextKey = "userID"
	// RequestIDKey is the context key for request ID
	RequestIDKey ContextKey = "requestID"
)

// GetUserIDFromContext extracts user ID from context
// First tries to get from AuthContext, then falls back to UserIDKey
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	// Try to get from AuthContext first (preferred method)
	if authCtx, err := domain.GetAuthContext(ctx); err == nil {
		return authCtx.UserID
	}

	// Fallback to UserIDKey for backward compatibility
	if userID, ok := ctx.Value(UserIDKey).(uuid.UUID); ok {
		return userID
	}
	return uuid.Nil
}

// GetUserIDFromRequest extracts user ID from request context (convenience wrapper)
func GetUserIDFromRequest(r *http.Request) uuid.UUID {
	return GetUserIDFromContext(r.Context())
}

// GetRequestIDFromContext extracts request ID from context
func GetRequestIDFromContext(ctx context.Context) string {
	if requestID, ok := ctx.Value(RequestIDKey).(string); ok {
		return requestID
	}
	return ""
}

// WithUserID adds user ID to context
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// WithRequestID adds request ID to context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}
