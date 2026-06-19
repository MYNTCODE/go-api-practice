package command

import (
	"context"
	"strings"

	"go-api-practice/internal/todo/domain"
)

type Repository interface {
	Create(ctx context.Context, input domain.CreateRequest) (domain.Item, error)
	Update(ctx context.Context, id int, input domain.UpdateRequest) (domain.Item, error)
	Delete(ctx context.Context, id int) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, input domain.CreateRequest) (domain.Item, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.Title == "" {
		return domain.Item{}, domain.ErrTitleRequired
	}

	return s.repository.Create(ctx, input)
}

func (s *Service) Update(ctx context.Context, id int, input domain.UpdateRequest) (domain.Item, error) {
	return s.repository.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id int) error {
	return s.repository.Delete(ctx, id)
}
