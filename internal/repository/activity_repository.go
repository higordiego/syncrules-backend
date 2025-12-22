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

// activityRepository implements ActivityRepository
type activityRepository struct {
	db *database.PostgresDB
}

// NewActivityRepository creates a new activity repository
func NewActivityRepository(db *database.PostgresDB) ActivityRepository {
	return &activityRepository{db: db}
}

func (r *activityRepository) Create(ctx context.Context, activity *domain.Activity) error {
	query := `
		INSERT INTO activities (id, user_id, type, description, metadata, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	if activity.Timestamp.IsZero() {
		activity.Timestamp = time.Now()
	}

	_, err := r.db.DB().ExecContext(ctx, query,
		activity.ID,
		activity.UserID,
		activity.Type,
		activity.Description,
		activity.Metadata,
		activity.Timestamp,
	)

	if err != nil {
		return fmt.Errorf("failed to create activity: %w", err)
	}

	return nil
}

func (r *activityRepository) GetByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType, limit, offset int) ([]*domain.Activity, error) {
	query := `
		SELECT id, user_id, type, description, metadata, timestamp
		FROM activities
		WHERE user_id = $1
	`
	args := []interface{}{userID}
	argIndex := 2

	if activityType != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*activityType))
		argIndex++
	}

	query += fmt.Sprintf(" ORDER BY timestamp DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, limit, offset)

	rows, err := r.db.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query activities: %w", err)
	}
	defer rows.Close()

	var activities []*domain.Activity
	for rows.Next() {
		activity := &domain.Activity{}
		var metadata sql.NullString

		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.Type,
			&activity.Description,
			&metadata,
			&activity.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity: %w", err)
		}

		if metadata.Valid {
			activity.Metadata = []byte(metadata.String)
		}

		activities = append(activities, activity)
	}

	return activities, nil
}

func (r *activityRepository) CountByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType) (int, error) {
	query := `SELECT COUNT(*) FROM activities WHERE user_id = $1`
	args := []interface{}{userID}

	if activityType != nil {
		query += " AND type = $2"
		args = append(args, string(*activityType))
	}

	var count int
	err := r.db.DB().QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count activities: %w", err)
	}

	return count, nil
}

func (r *activityRepository) GetRequestHistory(ctx context.Context, userID uuid.UUID, days int) ([]*domain.Activity, error) {
	query := `
		SELECT id, user_id, type, description, metadata, timestamp
		FROM activities
		WHERE user_id = $1 AND type = 'request' AND timestamp >= $2
		ORDER BY timestamp ASC
	`

	since := time.Now().AddDate(0, 0, -days)
	rows, err := r.db.DB().QueryContext(ctx, query, userID, since)
	if err != nil {
		return nil, fmt.Errorf("failed to query request history: %w", err)
	}
	defer rows.Close()

	var activities []*domain.Activity
	for rows.Next() {
		activity := &domain.Activity{}
		var metadata sql.NullString

		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.Type,
			&activity.Description,
			&metadata,
			&activity.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan activity: %w", err)
		}

		if metadata.Valid {
			activity.Metadata = []byte(metadata.String)
		}

		activities = append(activities, activity)
	}

	return activities, nil
}
