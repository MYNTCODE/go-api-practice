package query

import (
	"context"

	"go-api-practice/internal/todo/domain"
)

type Repository interface {
	List(ctx context.Context) ([]domain.Item, error)
	GetByID(ctx context.Context, id int) (domain.Item, error)
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context) ([]domain.Item, error) {
	return s.repository.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id int) (domain.Item, error) {
	return s.repository.GetByID(ctx, id)
}
