package httptransport

import (
	"go-api-practice/internal/todo/application/command"
	"go-api-practice/internal/todo/application/query"
)

type Handler struct {
	commandService *command.Service
	queryService   *query.Service
}

func NewHandler(
	commandService *command.Service,
	queryService *query.Service,
) *Handler {
	return &Handler{
		commandService: commandService,
		queryService:   queryService,
	}
}
