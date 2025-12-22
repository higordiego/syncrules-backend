package domain

import (
	"time"

	"github.com/google/uuid"
)

// DocumentType represents the type of document
type DocumentType string

const (
	DocumentTypeFile   DocumentType = "file"
	DocumentTypeFolder DocumentType = "folder"
)

// Document represents a document or folder in the system
type Document struct {
	ID         uuid.UUID    `json:"id"`
	UserID     uuid.UUID    `json:"userId"`
	Name       string       `json:"name"`
	Type       DocumentType `json:"type"`
	Content    *string      `json:"content,omitempty"` // Only for files
	ParentID   *uuid.UUID   `json:"parentId"`
	Size       int64        `json:"size"`     // Bytes
	MimeType   *string      `json:"mimeType"` // e.g., "text/markdown"
	StorageKey *string      `json:"-"`        // Key in file storage service
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
}

// IsFile checks if the document is a file
func (d *Document) IsFile() bool {
	return d.Type == DocumentTypeFile
}

// IsFolder checks if the document is a folder
func (d *Document) IsFolder() bool {
	return d.Type == DocumentTypeFolder
}

// CalculateSize calculates the size of the document from content
func (d *Document) CalculateSize() {
	if d.Content != nil {
		d.Size = int64(len(*d.Content))
	} else {
		d.Size = 0
	}
}
