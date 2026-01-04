package dto

// UpdateAccountRequest represents the request to update an account
type UpdateAccountRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
	Plan string `json:"plan" validate:"omitempty,plan"`
}
