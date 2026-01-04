package dto

// CreateMCPKeyRequest represents the request to create an MCP key
type CreateMCPKeyRequest struct {
	Name        string   `json:"name" validate:"required,min=1,max=100"`
	Description *string  `json:"description" validate:"omitempty,max=500"`
	Scope       string   `json:"scope" validate:"required,mcp_key_scope"`
	ProjectID   *string  `json:"projectId" validate:"omitempty,uuid4"`
	ProjectIDs  []string `json:"projectIds" validate:"omitempty,uuid4_array"`
}

// UpdateMCPKeyRequest represents the request to update an MCP key
type UpdateMCPKeyRequest struct {
	Name        string   `json:"name" validate:"omitempty,min=1,max=100"`
	Description *string  `json:"description" validate:"omitempty,max=500"`
	Scope       string   `json:"scope" validate:"omitempty,mcp_key_scope"`
	ProjectID   *string  `json:"projectId" validate:"omitempty,uuid4"`
	ProjectIDs  []string `json:"projectIds" validate:"omitempty,uuid4_array"`
}
