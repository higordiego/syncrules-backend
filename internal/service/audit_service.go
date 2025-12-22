package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// AuditService handles audit logging operations
type AuditService struct {
	auditRepo repository.AuditLogRepository
}

// NewAuditService creates a new audit service
func NewAuditService(auditRepo repository.AuditLogRepository) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
	}
}

// AuditRequest represents audit information from an HTTP request
type AuditRequest struct {
	UserID       *uuid.UUID
	Action       domain.AuditAction
	ResourceType domain.ResourceType
	ResourceID   *uuid.UUID
	Method       string
	Endpoint     string
	IPAddress    string
	UserAgent    string
	RequestBody  []byte
	Metadata     *domain.AuditMetadata
	StartTime    time.Time
}

// AuditResponse represents audit information from an HTTP response
type AuditResponse struct {
	Status       int
	ResponseBody []byte
	Error        error
}

// LogOperation logs an operation with request and response information
func (s *AuditService) LogOperation(ctx context.Context, req *AuditRequest, resp *AuditResponse) error {
	duration := time.Since(req.StartTime)
	durationMs := int(duration.Milliseconds())

	// Sanitize request body
	sanitizedRequestBody := domain.SanitizeRequestBody(req.RequestBody)

	// Prepare metadata
	metadataJSON, err := req.Metadata.ToJSON()
	if err != nil {
		metadataJSON = nil
	}

	// Prepare error message
	var errorMessage *string
	if resp.Error != nil {
		msg := resp.Error.Error()
		errorMessage = &msg
	}

	// Prepare response body (only log errors)
	var responseBody json.RawMessage
	if resp.Status >= 400 && len(resp.ResponseBody) > 0 {
		responseBody = resp.ResponseBody
	}

	auditLog := &domain.AuditLog{
		ID:             uuid.New(),
		UserID:         req.UserID,
		Action:         req.Action,
		ResourceType:   req.ResourceType,
		ResourceID:     req.ResourceID,
		Method:         req.Method,
		Endpoint:       req.Endpoint,
		IPAddress:      &req.IPAddress,
		UserAgent:      &req.UserAgent,
		RequestBody:    sanitizedRequestBody,
		ResponseStatus: &resp.Status,
		ResponseBody:   responseBody,
		Metadata:       metadataJSON,
		ErrorMessage:   errorMessage,
		DurationMs:     &durationMs,
		CreatedAt:      time.Now(),
	}

	return s.auditRepo.Create(ctx, auditLog)
}

// LogSimple logs a simple operation without full HTTP context
func (s *AuditService) LogSimple(ctx context.Context, userID *uuid.UUID, action domain.AuditAction, resourceType domain.ResourceType, resourceID *uuid.UUID, metadata *domain.AuditMetadata) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Method:       "INTERNAL",
		Endpoint:     "internal",
		CreatedAt:    time.Now(),
	}

	if metadata != nil {
		metadataJSON, err := metadata.ToJSON()
		if err == nil {
			auditLog.Metadata = metadataJSON
		}
	}

	return s.auditRepo.Create(ctx, auditLog)
}

// GetAuditLogs retrieves audit logs with filters
func (s *AuditService) GetAuditLogs(ctx context.Context, filters *repository.AuditLogFilters) ([]*domain.AuditLog, int, error) {
	return s.auditRepo.Search(ctx, filters)
}

// GetAuditLogsByUser retrieves audit logs for a specific user
func (s *AuditService) GetAuditLogsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	return s.auditRepo.GetByUserID(ctx, userID, limit, offset)
}

// GetAuditLogsByResource retrieves audit logs for a specific resource
func (s *AuditService) GetAuditLogsByResource(ctx context.Context, resourceType domain.ResourceType, resourceID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	return s.auditRepo.GetByResource(ctx, resourceType, resourceID, limit, offset)
}

// GetAuditLogsByAction retrieves audit logs for a specific action
func (s *AuditService) GetAuditLogsByAction(ctx context.Context, action domain.AuditAction, limit, offset int) ([]*domain.AuditLog, error) {
	return s.auditRepo.GetByAction(ctx, action, limit, offset)
}

// CreateAuditMetadata creates audit metadata with before/after values
func CreateAuditMetadata(before, after interface{}) (*domain.AuditMetadata, error) {
	metadata := &domain.AuditMetadata{}

	if before != nil {
		beforeJSON, err := json.Marshal(before)
		if err == nil {
			var beforeMap map[string]interface{}
			if err := json.Unmarshal(beforeJSON, &beforeMap); err == nil {
				metadata.Before = beforeMap
			}
		}
	}

	if after != nil {
		afterJSON, err := json.Marshal(after)
		if err == nil {
			var afterMap map[string]interface{}
			if err := json.Unmarshal(afterJSON, &afterMap); err == nil {
				metadata.After = afterMap
			}
		}
	}

	// Calculate changes
	if metadata.Before != nil && metadata.After != nil {
		changes := make(map[string]interface{})
		for key, afterValue := range metadata.After {
			beforeValue, exists := metadata.Before[key]
			if !exists || beforeValue != afterValue {
				changes[key] = map[string]interface{}{
					"before": beforeValue,
					"after":  afterValue,
				}
			}
		}
		if len(changes) > 0 {
			metadata.Changes = changes
		}
	}

	return metadata, nil
}
