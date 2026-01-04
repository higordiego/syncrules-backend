package dto

// CreateRuleRequest represents the request to create a rule
type CreateRuleRequest struct {
	ProjectID *string `json:"projectId" validate:"omitempty,uuid4"`
	FolderID  *string `json:"folderId" validate:"omitempty,uuid4"`
	Name      string  `json:"name" validate:"required,min=1,max=255"`
	Path      string  `json:"path" validate:"required,min=1,max=500"`
	Content   string  `json:"content" validate:"required,min=1"`
}

// UpdateRuleRequest represents the request to update a rule
type UpdateRuleRequest struct {
	Name    string `json:"name" validate:"omitempty,min=1,max=255"`
	Path    string `json:"path" validate:"omitempty,min=1,max=500"`
	Content string `json:"content" validate:"omitempty,min=1"`
}
