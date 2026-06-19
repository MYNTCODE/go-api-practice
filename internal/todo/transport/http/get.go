package httptransport

import (
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-api-practice/internal/todo/domain"
)

// GetByID returns a single todo by id.
//
// @Summary Get todo by id
// @Tags todos
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} domain.Item
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /todos/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "id must be a number"})
		return
	}

	item, err := h.queryService.GetByID(c.Request.Context(), id)
	if errors.Is(err, domain.ErrTodoNotFound) {
		c.JSON(nethttp.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	if err != nil {
		c.JSON(nethttp.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(nethttp.StatusOK, item)
}
