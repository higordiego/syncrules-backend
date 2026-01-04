package domain

import (
	"errors"
	"testing"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		appErr   *AppError
		want     string
		contains []string
	}{
		{
			name:     "error without underlying error",
			appErr:   NewAppError(ErrCodeValidation, "Invalid input"),
			contains: []string{"VALIDATION_ERROR", "Invalid input"},
		},
		{
			name:     "error with underlying error",
			appErr:   NewAppError(ErrCodeInternal, "Database error").WithError(errors.New("connection failed")),
			contains: []string{"INTERNAL_ERROR", "Database error", "connection failed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.appErr.Error()
			for _, want := range tt.contains {
				if !contains(got, want) {
					t.Errorf("AppError.Error() = %v, should contain %v", got, want)
				}
			}
		})
	}
}

func TestAppError_WithDetails(t *testing.T) {
	err := NewAppError(ErrCodeValidation, "Invalid input")
	err.WithDetails("field", "email")
	err.WithDetails("reason", "invalid format")

	if err.Details["field"] != "email" {
		t.Errorf("Expected Details['field'] = 'email', got %v", err.Details["field"])
	}
	if err.Details["reason"] != "invalid format" {
		t.Errorf("Expected Details['reason'] = 'invalid format', got %v", err.Details["reason"])
	}
}

func TestAppError_WithError(t *testing.T) {
	underlyingErr := errors.New("underlying error")
	err := NewAppError(ErrCodeInternal, "Operation failed").WithError(underlyingErr)

	if err.Err != underlyingErr {
		t.Errorf("Expected Err = underlyingErr, got %v", err.Err)
	}

	if err.Unwrap() != underlyingErr {
		t.Errorf("Expected Unwrap() = underlyingErr, got %v", err.Unwrap())
	}
}

func TestNewAppError(t *testing.T) {
	err := NewAppError(ErrCodeNotFound, "Resource not found")

	if err.Code != ErrCodeNotFound {
		t.Errorf("Expected Code = ErrCodeNotFound, got %v", err.Code)
	}
	if err.Message != "Resource not found" {
		t.Errorf("Expected Message = 'Resource not found', got %v", err.Message)
	}
	if err.Details == nil {
		t.Error("Expected Details to be initialized, got nil")
	}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
