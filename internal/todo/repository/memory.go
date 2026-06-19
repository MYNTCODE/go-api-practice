package repository

import (
	"context"
	"sync"

	"go-api-practice/internal/todo/domain"
)

type InMemoryRepository struct {
	mu     sync.Mutex
	nextID int
	items  []domain.Item
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		nextID: 3,
		items: []domain.Item{
			{
				ID:          1,
				Title:       "Learn Gin routing",
				Description: "Understand routes, handlers, and request flow",
				Done:        true,
			},
			{
				ID:          2,
				Title:       "Build first CRUD API",
				Description: "Add create, list, get, update, and delete endpoints",
				Done:        false,
			},
		},
	}
}

func (r *InMemoryRepository) List(ctx context.Context) ([]domain.Item, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	items := make([]domain.Item, len(r.items))
	copy(items, r.items)
	return items, nil
}

func (r *InMemoryRepository) GetByID(ctx context.Context, id int) (domain.Item, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, item := range r.items {
		if item.ID == id {
			return item, nil
		}
	}

	return domain.Item{}, domain.ErrTodoNotFound
}

func (r *InMemoryRepository) Create(ctx context.Context, input domain.CreateRequest) (domain.Item, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	item := domain.Item{
		ID:          r.nextID,
		Title:       input.Title,
		Description: input.Description,
		Done:        false,
	}

	r.nextID++
	r.items = append(r.items, item)
	return item, nil
}

func (r *InMemoryRepository) Update(ctx context.Context, id int, input domain.UpdateRequest) (domain.Item, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, item := range r.items {
		if item.ID != id {
			continue
		}

		if input.Title != nil {
			item.Title = *input.Title
		}

		if input.Description != nil {
			item.Description = *input.Description
		}

		if input.Done != nil {
			item.Done = *input.Done
		}

		r.items[index] = item
		return item, nil
	}

	return domain.Item{}, domain.ErrTodoNotFound
}

func (r *InMemoryRepository) Delete(ctx context.Context, id int) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, item := range r.items {
		if item.ID != id {
			continue
		}

		r.items = append(r.items[:index], r.items[index+1:]...)
		return nil
	}

	return domain.ErrTodoNotFound
}
