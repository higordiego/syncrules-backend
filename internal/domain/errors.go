package domain

import "fmt"

// ErrorCode represents an error code
type ErrorCode string

const (
	// Authentication errors
	ErrCodeAuthRequired     ErrorCode = "AUTH_REQUIRED"
	ErrCodeAuthInvalid      ErrorCode = "AUTH_INVALID"
	ErrCodeAuthExpired      ErrorCode = "AUTH_EXPIRED"
	ErrCodeGoogleAuthFailed ErrorCode = "AUTH_GOOGLE_FAILED"
	ErrCodeInvalidCode      ErrorCode = "AUTH_INVALID_CODE"

	// Authorization errors
	ErrCodeForbidden ErrorCode = "FORBIDDEN"

	// Not found errors
	ErrCodeNotFound ErrorCode = "NOT_FOUND"

	// Conflict errors
	ErrCodeConflict ErrorCode = "CONFLICT"

	// Validation errors
	ErrCodeValidation      ErrorCode = "VALIDATION_ERROR"
	ErrCodeValidationError ErrorCode = "VALIDATION_ERROR"

	// Limit errors
	ErrCodeLimitExceeded ErrorCode = "LIMIT_EXCEEDED"
	ErrCodeStorageFull   ErrorCode = "STORAGE_FULL"

	// File errors
	ErrCodeFileTooLarge    ErrorCode = "FILE_TOO_LARGE"
	ErrCodeInvalidFileType ErrorCode = "INVALID_FILE_TYPE"

	// Operation errors
	ErrCodeInvalidOperation ErrorCode = "INVALID_OPERATION"
	ErrCodeInvalidKeyFormat ErrorCode = "INVALID_KEY_FORMAT"

	// Sync errors
	ErrCodeSyncFailed ErrorCode = "SYNC_FAILED"

	// Rate limiting
	ErrCodeRateLimitExceeded ErrorCode = "RATE_LIMIT_EXCEEDED"

	// Internal errors
	ErrCodeInternal ErrorCode = "INTERNAL_ERROR"
)

// AppError represents an application error
type AppError struct {
	Code    ErrorCode
	Message string
	Details map[string]interface{}
	Err     error
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError
func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	e.Details[key] = value
	return e
}

// WithError wraps an underlying error
func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}
