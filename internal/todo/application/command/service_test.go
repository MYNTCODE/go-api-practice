package command

import (
	"context"
	"testing"

	"go-api-practice/internal/todo/domain"
	"go-api-practice/internal/todo/repository"
)

func TestServiceCreateTrimsFields(t *testing.T) {
	repo := repository.NewInMemoryRepository()
	service := NewService(repo)

	item, err := service.Create(context.Background(), domain.CreateRequest{
		Title:       "  learn create  ",
		Description: "  trim me too  ",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if item.Title != "learn create" {
		t.Fatalf("expected trimmed title, got %q", item.Title)
	}

	if item.Description != "trim me too" {
		t.Fatalf("expected trimmed description, got %q", item.Description)
	}

	if item.ID == 0 {
		t.Fatal("expected created item to have id")
	}
}

func TestServiceCreateRejectsBlankTitle(t *testing.T) {
	repo := repository.NewInMemoryRepository()
	service := NewService(repo)

	_, err := service.Create(context.Background(), domain.CreateRequest{Title: "   "})
	if err == nil {
		t.Fatal("expected error for blank title")
	}

	if err != domain.ErrTitleRequired {
		t.Fatalf("expected ErrTitleRequired, got %v", err)
	}
}
