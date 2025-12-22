package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// AuditLogRepository defines the interface for audit log data access
type AuditLogRepository interface {
	Create(ctx context.Context, log *domain.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error)
	GetByResource(ctx context.Context, resourceType domain.ResourceType, resourceID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error)
	GetByAction(ctx context.Context, action domain.AuditAction, limit, offset int) ([]*domain.AuditLog, error)
	Search(ctx context.Context, filters *AuditLogFilters) ([]*domain.AuditLog, int, error)
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)
}

// AuditLogFilters holds filter criteria for audit log search
type AuditLogFilters struct {
	UserID       *uuid.UUID
	Action       *domain.AuditAction
	ResourceType *domain.ResourceType
	ResourceID   *uuid.UUID
	StartDate    *time.Time
	EndDate      *time.Time
	IPAddress    *string
	Limit        int
	Offset       int
}

// auditLogRepository implements AuditLogRepository
type auditLogRepository struct {
	db *database.PostgresDB
}

// NewAuditLogRepository creates a new audit log repository
func NewAuditLogRepository(db *database.PostgresDB) AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id, user_id, action, resource_type, resource_id,
			method, endpoint, ip_address, user_agent,
			request_body, response_status, response_body,
			metadata, error_message, duration_ms, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`

	_, err := r.db.DB().ExecContext(ctx, query,
		log.ID,
		log.UserID,
		log.Action,
		log.ResourceType,
		log.ResourceID,
		log.Method,
		log.Endpoint,
		log.IPAddress,
		log.UserAgent,
		log.RequestBody,
		log.ResponseStatus,
		log.ResponseBody,
		log.Metadata,
		log.ErrorMessage,
		log.DurationMs,
		log.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}

func (r *auditLogRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource_type, resource_id,
		       method, endpoint, ip_address, user_agent,
		       request_body, response_status, response_body,
		       metadata, error_message, duration_ms, created_at
		FROM audit_logs
		WHERE id = $1
	`

	log := &domain.AuditLog{}
	var userID, resourceID sql.NullString
	var ipAddress, userAgent, errorMessage sql.NullString
	var responseStatus, durationMs sql.NullInt32
	var requestBody, responseBody, metadata sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&log.ID,
		&userID,
		&log.Action,
		&log.ResourceType,
		&resourceID,
		&log.Method,
		&log.Endpoint,
		&ipAddress,
		&userAgent,
		&requestBody,
		&responseStatus,
		&responseBody,
		&metadata,
		&errorMessage,
		&durationMs,
		&log.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("audit log not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get audit log: %w", err)
	}

	if userID.Valid {
		uid := uuid.MustParse(userID.String)
		log.UserID = &uid
	}
	if resourceID.Valid {
		rid := uuid.MustParse(resourceID.String)
		log.ResourceID = &rid
	}
	if ipAddress.Valid {
		log.IPAddress = &ipAddress.String
	}
	if userAgent.Valid {
		log.UserAgent = &userAgent.String
	}
	if errorMessage.Valid {
		log.ErrorMessage = &errorMessage.String
	}
	if responseStatus.Valid {
		status := int(responseStatus.Int32)
		log.ResponseStatus = &status
	}
	if durationMs.Valid {
		duration := int(durationMs.Int32)
		log.DurationMs = &duration
	}
	if requestBody.Valid {
		log.RequestBody = []byte(requestBody.String)
	}
	if responseBody.Valid {
		log.ResponseBody = []byte(responseBody.String)
	}
	if metadata.Valid {
		log.Metadata = []byte(metadata.String)
	}

	return log, nil
}

func (r *auditLogRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource_type, resource_id,
		       method, endpoint, ip_address, user_agent,
		       request_body, response_status, response_body,
		       metadata, error_message, duration_ms, created_at
		FROM audit_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	return r.queryAuditLogs(ctx, query, userID, limit, offset)
}

func (r *auditLogRepository) GetByResource(ctx context.Context, resourceType domain.ResourceType, resourceID uuid.UUID, limit, offset int) ([]*domain.AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource_type, resource_id,
		       method, endpoint, ip_address, user_agent,
		       request_body, response_status, response_body,
		       metadata, error_message, duration_ms, created_at
		FROM audit_logs
		WHERE resource_type = $1 AND resource_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`

	return r.queryAuditLogs(ctx, query, resourceType, resourceID, limit, offset)
}

func (r *auditLogRepository) GetByAction(ctx context.Context, action domain.AuditAction, limit, offset int) ([]*domain.AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource_type, resource_id,
		       method, endpoint, ip_address, user_agent,
		       request_body, response_status, response_body,
		       metadata, error_message, duration_ms, created_at
		FROM audit_logs
		WHERE action = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	return r.queryAuditLogs(ctx, query, action, limit, offset)
}

func (r *auditLogRepository) Search(ctx context.Context, filters *AuditLogFilters) ([]*domain.AuditLog, int, error) {
	where := []string{}
	args := []interface{}{}
	argIndex := 1

	if filters.UserID != nil {
		where = append(where, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, *filters.UserID)
		argIndex++
	}

	if filters.Action != nil {
		where = append(where, fmt.Sprintf("action = $%d", argIndex))
		args = append(args, string(*filters.Action))
		argIndex++
	}

	if filters.ResourceType != nil {
		where = append(where, fmt.Sprintf("resource_type = $%d", argIndex))
		args = append(args, string(*filters.ResourceType))
		argIndex++
	}

	if filters.ResourceID != nil {
		where = append(where, fmt.Sprintf("resource_id = $%d", argIndex))
		args = append(args, *filters.ResourceID)
		argIndex++
	}

	if filters.StartDate != nil {
		where = append(where, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filters.StartDate)
		argIndex++
	}

	if filters.EndDate != nil {
		where = append(where, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filters.EndDate)
		argIndex++
	}

	if filters.IPAddress != nil {
		where = append(where, fmt.Sprintf("ip_address = $%d", argIndex))
		args = append(args, *filters.IPAddress)
		argIndex++
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + fmt.Sprintf("%s", where[0])
		for i := 1; i < len(where); i++ {
			whereClause += " AND " + where[i]
		}
	}

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit_logs %s", whereClause)
	var total int
	err := r.db.DB().QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	// Data query
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	offset := filters.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, user_id, action, resource_type, resource_id,
		       method, endpoint, ip_address, user_agent,
		       request_body, response_status, response_body,
		       metadata, error_message, duration_ms, created_at
		FROM audit_logs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)
	logs, err := r.queryAuditLogs(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

func (r *auditLogRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM audit_logs WHERE user_id = $1`

	var count int
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	return count, nil
}

func (r *auditLogRepository) queryAuditLogs(ctx context.Context, query string, args ...interface{}) ([]*domain.AuditLog, error) {
	rows, err := r.db.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*domain.AuditLog
	for rows.Next() {
		log := &domain.AuditLog{}
		var userID, resourceID sql.NullString
		var ipAddress, userAgent, errorMessage sql.NullString
		var responseStatus, durationMs sql.NullInt32
		var requestBody, responseBody, metadata sql.NullString

		err := rows.Scan(
			&log.ID,
			&userID,
			&log.Action,
			&log.ResourceType,
			&resourceID,
			&log.Method,
			&log.Endpoint,
			&ipAddress,
			&userAgent,
			&requestBody,
			&responseStatus,
			&responseBody,
			&metadata,
			&errorMessage,
			&durationMs,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}

		if userID.Valid {
			uid := uuid.MustParse(userID.String)
			log.UserID = &uid
		}
		if resourceID.Valid {
			rid := uuid.MustParse(resourceID.String)
			log.ResourceID = &rid
		}
		if ipAddress.Valid {
			log.IPAddress = &ipAddress.String
		}
		if userAgent.Valid {
			log.UserAgent = &userAgent.String
		}
		if errorMessage.Valid {
			log.ErrorMessage = &errorMessage.String
		}
		if responseStatus.Valid {
			status := int(responseStatus.Int32)
			log.ResponseStatus = &status
		}
		if durationMs.Valid {
			duration := int(durationMs.Int32)
			log.DurationMs = &duration
		}
		if requestBody.Valid {
			log.RequestBody = []byte(requestBody.String)
		}
		if responseBody.Valid {
			log.ResponseBody = []byte(responseBody.String)
		}
		if metadata.Valid {
			log.Metadata = []byte(metadata.String)
		}

		logs = append(logs, log)
	}

	return logs, nil
}
