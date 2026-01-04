package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var (
	// validate is a singleton validator instance
	validate *validator.Validate
)

func init() {
	validate = validator.New()

	// Register custom validators
	registerCustomValidators()
}

// registerCustomValidators registers custom validation functions
func registerCustomValidators() {
	// UUID4 validator
	validate.RegisterValidation("uuid4", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.String {
			return false
		}
		_, err := uuid.Parse(field.String())
		return err == nil
	})

	// UUID4 array validator
	validate.RegisterValidation("uuid4_array", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.Slice {
			return false
		}
		for i := 0; i < field.Len(); i++ {
			elem := field.Index(i)
			if elem.Kind() == reflect.String {
				_, err := uuid.Parse(elem.String())
				if err != nil {
					return false
				}
			} else if elem.Kind() == reflect.Interface {
				str, ok := elem.Interface().(string)
				if !ok {
					return false
				}
				_, err := uuid.Parse(str)
				if err != nil {
					return false
				}
			}
		}
		return true
	})

	// MCPKeyScope enum validator
	validate.RegisterValidation("mcp_key_scope", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.String {
			return false
		}
		scope := domain.MCPKeyScope(field.String())
		return scope == domain.MCPKeyScopeAllProjects ||
			scope == domain.MCPKeyScopeAccount ||
			scope == domain.MCPKeyScopeProject
	})

	// Plan enum validator
	validate.RegisterValidation("plan", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.String {
			return false
		}
		plan := domain.Plan(field.String())
		return plan.IsValid()
	})

	// AccountRole enum validator
	validate.RegisterValidation("account_role", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.String {
			return false
		}
		role := domain.AccountRole(field.String())
		return role.IsValid()
	})
}

// ValidationError represents a structured validation error
type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// ValidationErrorResponse represents the API response for validation errors
type ValidationErrorResponse struct {
	Success bool              `json:"success"`
	Error   ValidationDetails `json:"error"`
}

type ValidationDetails struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  []ValidationError `json:"fields,omitempty"`
}

// ValidateStruct validates a struct using the validator
func ValidateStruct(input interface{}) error {
	if err := validate.Struct(input); err != nil {
		return convertValidationError(err)
	}
	return nil
}

// convertValidationError converts validator errors to domain errors
func convertValidationError(err error) error {
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return domain.NewAppError(domain.ErrCodeValidation, "Validation failed")
	}

	var fieldErrors []ValidationError
	var messages []string

	for _, ve := range validationErrors {
		field := ve.Field()
		tag := ve.Tag()
		param := ve.Param()

		// Generate human-readable message
		message := getValidationMessage(field, tag, param)
		messages = append(messages, message)

		fieldErrors = append(fieldErrors, ValidationError{
			Field:   field,
			Tag:     tag,
			Message: message,
		})
	}

	// Create a single error message
	errorMessage := strings.Join(messages, "; ")
	if len(messages) == 1 {
		errorMessage = messages[0]
	}

	appErr := domain.NewAppError(domain.ErrCodeValidation, errorMessage)
	appErr.Details["fields"] = fieldErrors
	return appErr
}

// getValidationMessage returns a human-readable validation message
func getValidationMessage(field, tag, param string) string {
	fieldName := toHumanReadable(field)

	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", fieldName)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", fieldName, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", fieldName, param)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fieldName)
	case "uuid4":
		return fmt.Sprintf("%s must be a valid UUID", fieldName)
	case "uuid4_array":
		return fmt.Sprintf("%s must contain valid UUIDs", fieldName)
	case "mcp_key_scope":
		return fmt.Sprintf("%s must be one of: all_projects, account, project", fieldName)
	case "plan":
		return fmt.Sprintf("%s must be a valid plan type", fieldName)
	case "account_role":
		return fmt.Sprintf("%s must be a valid account role", fieldName)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fieldName, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", fieldName, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", fieldName, param)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", fieldName, param)
	default:
		return fmt.Sprintf("%s is invalid", fieldName)
	}
}

// toHumanReadable converts a field name to human-readable format
func toHumanReadable(field string) string {
	// Convert camelCase/PascalCase to Title Case
	var result strings.Builder
	for i, r := range field {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteString(" ")
		}
		result.WriteRune(r)
	}
	caser := cases.Title(language.English)
	return caser.String(result.String())
}

// DecodeAndValidateJSON decodes JSON request body and validates it
// It rejects unknown fields and enforces type safety
// Limits body size to 1MB to prevent DoS attacks
func DecodeAndValidateJSON(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	// Limit body size to 1MB to prevent DoS
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	// Create decoder with strict settings
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Reject unknown fields for security

	// Decode JSON
	if err := decoder.Decode(dst); err != nil {
		// Handle body size limit
		if err.Error() == "http: request body too large" {
			return domain.NewAppError(domain.ErrCodeValidation, "Request body too large (max 1MB)")
		}
		// Handle JSON syntax errors
		if jsonErr, ok := err.(*json.SyntaxError); ok {
			return domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Invalid JSON syntax at position %d", jsonErr.Offset))
		}
		if jsonErr, ok := err.(*json.UnmarshalTypeError); ok {
			return domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Invalid type for field '%s': expected %s, got %s", jsonErr.Field, jsonErr.Type, jsonErr.Value))
		}
		if strings.Contains(err.Error(), "unknown field") {
			return domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf("Unknown field in request: %s", err.Error()))
		}
		return domain.NewAppError(domain.ErrCodeValidation, "Invalid request body format")
	}

	// Validate struct
	if err := ValidateStruct(dst); err != nil {
		return err
	}

	return nil
}

// WriteValidationError writes a validation error response
func WriteValidationError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	appErr, ok := err.(*domain.AppError)
	if !ok {
		// Fallback for non-domain errors
		json.NewEncoder(w).Encode(ValidationErrorResponse{
			Success: false,
			Error: ValidationDetails{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	// Extract field errors from details if available
	var fieldErrors []ValidationError
	if appErr.Details != nil {
		if fields, ok := appErr.Details["fields"].([]ValidationError); ok {
			fieldErrors = fields
		}
	}

	json.NewEncoder(w).Encode(ValidationErrorResponse{
		Success: false,
		Error: ValidationDetails{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Fields:  fieldErrors,
		},
	})
}
