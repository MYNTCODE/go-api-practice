package httptransport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"go-api-practice/internal/todo/application/command"
	"go-api-practice/internal/todo/application/query"
	"go-api-practice/internal/todo/domain"
	"go-api-practice/internal/todo/repository"
)

func TestCreateHandlerReturnsCreatedTodo(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewInMemoryRepository()
	handler := NewHandler(
		command.NewService(repo),
		query.NewService(repo),
	)

	router := gin.New()
	router.POST("/todos", handler.Create)

	body := bytes.NewBufferString(`{"title":"Learn create endpoint","description":"Write the first create payload"}`)
	request := httptest.NewRequest(http.MethodPost, "/todos", body)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	var item domain.Item
	if err := json.Unmarshal(recorder.Body.Bytes(), &item); err != nil {
		t.Fatalf("expected valid json response, got %v", err)
	}

	if item.Title != "Learn create endpoint" {
		t.Fatalf("expected title to match request, got %q", item.Title)
	}

	if item.Description != "Write the first create payload" {
		t.Fatalf("expected description to match request, got %q", item.Description)
	}
}

func TestCreateHandlerRejectsBlankTitle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repository.NewInMemoryRepository()
	handler := NewHandler(
		command.NewService(repo),
		query.NewService(repo),
	)

	router := gin.New()
	router.POST("/todos", handler.Create)

	body := bytes.NewBufferString(`{"title":"   "}`)
	request := httptest.NewRequest(http.MethodPost, "/todos", body)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}
