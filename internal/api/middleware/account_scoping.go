package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

const (
	// AccountIDHeader is the HTTP header name for account ID
	AccountIDHeader = "X-Account-Id"
	// AccountIDKey is the context key for account ID
	AccountIDKey ContextKey = "accountID"
)

// AccountScopingMiddleware creates middleware that validates X-Account-Id header
// and ensures the authenticated user belongs to that account.
// This middleware MUST be applied after AuthMiddleware.
func AccountScopingMiddleware(accountRepo repository.AccountRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get authenticated user from context
			authCtx, err := domain.GetAuthContext(r.Context())
			if err != nil {
				writeError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Authentication required"), http.StatusUnauthorized)
				return
			}

			// Extract X-Account-Id from header
			accountIDStr := r.Header.Get(AccountIDHeader)
			if accountIDStr == "" {
				writeAccountScopingError(w, domain.NewAppError(domain.ErrCodeValidation, "X-Account-Id header is required"), http.StatusBadRequest)
				return
			}

			// Validate UUID format
			accountID, err := uuid.Parse(strings.TrimSpace(accountIDStr))
			if err != nil {
				writeAccountScopingError(w, domain.NewAppError(domain.ErrCodeValidation, "Invalid account ID format"), http.StatusBadRequest)
				return
			}

			// Validate user is member of the account (IDOR protection)
			_, err = accountRepo.GetMember(r.Context(), accountID, authCtx.UserID)
			if err != nil {
				// Do not reveal if account exists or not - return generic forbidden
				writeAccountScopingError(w, domain.NewAppError(domain.ErrCodeForbidden, "Access denied"), http.StatusForbidden)
				return
			}

			// Inject accountID into context
			ctx := context.WithValue(r.Context(), AccountIDKey, accountID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetAccountIDFromContext extracts account ID from context
func GetAccountIDFromContext(ctx context.Context) (uuid.UUID, error) {
	accountID, ok := ctx.Value(AccountIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeValidation, "Account ID not found in context")
	}
	if accountID == uuid.Nil {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeValidation, "Account ID is nil")
	}
	return accountID, nil
}

// GetAccountIDFromRequest extracts account ID from request context (convenience wrapper)
func GetAccountIDFromRequest(r *http.Request) (uuid.UUID, error) {
	return GetAccountIDFromContext(r.Context())
}

// WithAccountID adds account ID to context
func WithAccountID(ctx context.Context, accountID uuid.UUID) context.Context {
	return context.WithValue(ctx, AccountIDKey, accountID)
}

// writeAccountScopingError writes error response for account scoping middleware
// Uses the same writeError function from auth.go but with a different name to avoid conflicts
func writeAccountScopingError(w http.ResponseWriter, err *domain.AppError, statusCode int) {
	writeError(w, err, statusCode)
}
