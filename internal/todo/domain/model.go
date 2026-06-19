package domain

type Item struct {
	ID          int    `json:"id" example:"1"`
	Title       string `json:"title" example:"Learn request binding"`
	Description string `json:"description" example:"Read Gin binding and validation examples"`
	Done        bool   `json:"done" example:"false"`
}
