package domain

type CreateRequest struct {
	Title       string `json:"title" binding:"required" example:"Learn request binding"`
	Description string `json:"description" example:"Read Gin binding and validation examples"`
}

type UpdateRequest struct {
	Title       *string `json:"title" example:"Build CRUD with Gin"`
	Description *string `json:"description" example:"Update the todo with better wording"`
	Done        *bool   `json:"done" example:"true"`
}
