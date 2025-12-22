package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// documentRepository implements DocumentRepository
type documentRepository struct {
	db *database.PostgresDB
}

// NewDocumentRepository creates a new document repository
func NewDocumentRepository(db *database.PostgresDB) DocumentRepository {
	return &documentRepository{db: db}
}

func (r *documentRepository) Create(ctx context.Context, doc *domain.Document) error {
	query := `
		INSERT INTO documents (id, user_id, name, type, content, parent_id, size, mime_type, storage_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	now := time.Now()
	doc.CreatedAt = now
	doc.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		doc.ID,
		doc.UserID,
		doc.Name,
		doc.Type,
		doc.Content,
		doc.ParentID,
		doc.Size,
		doc.MimeType,
		doc.StorageKey,
		doc.CreatedAt,
		doc.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}

	return nil
}

func (r *documentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	query := `
		SELECT id, user_id, name, type, content, parent_id, size, mime_type, storage_key, created_at, updated_at
		FROM documents
		WHERE id = $1
	`

	doc := &domain.Document{}
	var content, mimeType, storageKey sql.NullString
	var parentID sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&doc.ID,
		&doc.UserID,
		&doc.Name,
		&doc.Type,
		&content,
		&parentID,
		&doc.Size,
		&mimeType,
		&storageKey,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if content.Valid {
		doc.Content = &content.String
	}
	if parentID.Valid {
		pid := uuid.MustParse(parentID.String)
		doc.ParentID = &pid
	}
	if mimeType.Valid {
		doc.MimeType = &mimeType.String
	}
	if storageKey.Valid {
		doc.StorageKey = &storageKey.String
	}

	return doc, nil
}

func (r *documentRepository) GetByUserID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, docType *domain.DocumentType) ([]*domain.Document, error) {
	query := `
		SELECT id, user_id, name, type, content, parent_id, size, mime_type, storage_key, created_at, updated_at
		FROM documents
		WHERE user_id = $1
	`
	args := []interface{}{userID}
	argIndex := 2

	if parentID != nil {
		query += fmt.Sprintf(" AND parent_id = $%d", argIndex)
		args = append(args, *parentID)
		argIndex++
	} else {
		query += " AND parent_id IS NULL"
	}

	if docType != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*docType))
		argIndex++
	}

	query += " ORDER BY type DESC, name ASC"

	rows, err := r.db.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query documents: %w", err)
	}
	defer rows.Close()

	var documents []*domain.Document
	for rows.Next() {
		doc := &domain.Document{}
		var content, mimeType, storageKey sql.NullString
		var parentID sql.NullString

		err := rows.Scan(
			&doc.ID,
			&doc.UserID,
			&doc.Name,
			&doc.Type,
			&content,
			&parentID,
			&doc.Size,
			&mimeType,
			&storageKey,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if content.Valid {
			doc.Content = &content.String
		}
		if parentID.Valid {
			pid := uuid.MustParse(parentID.String)
			doc.ParentID = &pid
		}
		if mimeType.Valid {
			doc.MimeType = &mimeType.String
		}
		if storageKey.Valid {
			doc.StorageKey = &storageKey.String
		}

		documents = append(documents, doc)
	}

	return documents, nil
}

func (r *documentRepository) GetByParentID(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID) ([]*domain.Document, error) {
	return r.GetByUserID(ctx, userID, parentID, nil)
}

func (r *documentRepository) Search(ctx context.Context, userID uuid.UUID, query string, docType *domain.DocumentType) ([]*domain.Document, error) {
	sqlQuery := `
		SELECT id, user_id, name, type, content, parent_id, size, mime_type, storage_key, created_at, updated_at
		FROM documents
		WHERE user_id = $1 AND LOWER(name) LIKE LOWER($2)
	`
	args := []interface{}{userID, "%" + query + "%"}

	if docType != nil {
		sqlQuery += " AND type = $3"
		args = append(args, string(*docType))
	}

	sqlQuery += " ORDER BY type DESC, name ASC"

	rows, err := r.db.DB().QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}
	defer rows.Close()

	var documents []*domain.Document
	for rows.Next() {
		doc := &domain.Document{}
		var content, mimeType, storageKey sql.NullString
		var parentID sql.NullString

		err := rows.Scan(
			&doc.ID,
			&doc.UserID,
			&doc.Name,
			&doc.Type,
			&content,
			&parentID,
			&doc.Size,
			&mimeType,
			&storageKey,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if content.Valid {
			doc.Content = &content.String
		}
		if parentID.Valid {
			pid := uuid.MustParse(parentID.String)
			doc.ParentID = &pid
		}
		if mimeType.Valid {
			doc.MimeType = &mimeType.String
		}
		if storageKey.Valid {
			doc.StorageKey = &storageKey.String
		}

		documents = append(documents, doc)
	}

	return documents, nil
}

func (r *documentRepository) Update(ctx context.Context, doc *domain.Document) error {
	query := `
		UPDATE documents
		SET name = $2, content = $3, size = $4, mime_type = $5, updated_at = $6
		WHERE id = $1
	`

	doc.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		doc.ID,
		doc.Name,
		doc.Content,
		doc.Size,
		doc.MimeType,
		doc.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (r *documentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM documents WHERE id = $1`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (r *documentRepository) DeleteRecursive(ctx context.Context, id uuid.UUID) (int, int64, error) {
	// Get all descendant IDs and calculate total size
	var descendantIDs []uuid.UUID
	var totalSize int64

	var collectDescendants func(parentID uuid.UUID) error
	collectDescendants = func(parentID uuid.UUID) error {
		query := `SELECT id, size FROM documents WHERE parent_id = $1`
		rows, err := r.db.DB().QueryContext(ctx, query, parentID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var childID uuid.UUID
			var size int64
			if err := rows.Scan(&childID, &size); err != nil {
				return err
			}
			descendantIDs = append(descendantIDs, childID)
			totalSize += size
			if err := collectDescendants(childID); err != nil {
				return err
			}
		}
		return nil
	}

	// Get the document itself
	doc, err := r.GetByID(ctx, id)
	if err != nil {
		return 0, 0, err
	}
	totalSize += doc.Size

	// Collect all descendants
	if err := collectDescendants(id); err != nil {
		return 0, 0, fmt.Errorf("failed to collect descendants: %w", err)
	}

	// Delete all descendants and the document itself
	allIDs := append(descendantIDs, id)
	placeholders := make([]string, len(allIDs))
	args := make([]interface{}, len(allIDs))
	for i, id := range allIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`DELETE FROM documents WHERE id IN (%s)`, strings.Join(placeholders, ","))
	_, err = r.db.DB().ExecContext(ctx, query, args...)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to delete documents: %w", err)
	}

	return len(allIDs), totalSize, nil
}

func (r *documentRepository) GetPath(ctx context.Context, id uuid.UUID) ([]*domain.Document, error) {
	var path []*domain.Document

	currentID := id
	for {
		doc, err := r.GetByID(ctx, currentID)
		if err != nil {
			return nil, err
		}

		path = append([]*domain.Document{doc}, path...)

		if doc.ParentID == nil {
			break
		}
		currentID = *doc.ParentID
	}

	return path, nil
}

func (r *documentRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM documents WHERE user_id = $1 AND type = 'file'`

	var count int
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}

	return count, nil
}

func (r *documentRepository) GetTotalStorageByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COALESCE(SUM(size), 0) FROM documents WHERE user_id = $1 AND type = 'file'`

	var totalSize int64
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(&totalSize)
	if err != nil {
		return 0, fmt.Errorf("failed to get total storage: %w", err)
	}

	return totalSize, nil
}
