package domain

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID       uuid.UUID `json:"sub"`              // Standard subject claim
	LegacyUserID uuid.UUID `json:"userId,omitempty"` // Legacy claim for backward compatibility
	AccountID    string    `json:"accountId"`        // Account context
	Email        string    `json:"email"`
	Plan         Plan      `json:"plan"`
	Roles        []string  `json:"roles,omitempty"`
	jwt.RegisteredClaims
}

// ContextKey is a type for context keys to avoid collisions
type ContextKey string

const (
	// ContextKeyAuth is the key for the AuthContext in the request context
	ContextKeyAuth ContextKey = "auth_context"
	// ContextKeyRequestID is the key for the RequestID
	ContextKeyRequestID ContextKey = "request_id"
)

// AuthContext holds the authenticated user's context
type AuthContext struct {
	UserID    uuid.UUID
	AccountID uuid.UUID
	Email     string
	Roles     []string
}

// GetAuthContext retrieves the AuthContext from the context
func GetAuthContext(ctx context.Context) (*AuthContext, error) {
	authCtx, ok := ctx.Value(ContextKeyAuth).(*AuthContext)
	if !ok {
		return nil, NewAppError(ErrCodeAuthRequired, "No auth context found")
	}
	return authCtx, nil
}
