package repository

import (
	"context"

	"go-api-practice/internal/todo/domain"
)

type Store interface {
	List(ctx context.Context) ([]domain.Item, error)
	GetByID(ctx context.Context, id int) (domain.Item, error)
	Create(ctx context.Context, input domain.CreateRequest) (domain.Item, error)
	Update(ctx context.Context, id int, input domain.UpdateRequest) (domain.Item, error)
	Delete(ctx context.Context, id int) error
}
