package httptransport

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"go-api-practice/internal/todo/domain"
)

// Create creates a new todo.
//
// @Summary Create todo
// @Tags todos
// @Accept json
// @Produce json
// @Param input body domain.CreateRequest true "Todo payload"
// @Success 201 {object} domain.Item
// @Failure 400 {object} map[string]string
// @Router /todos [post]
func (h *Handler) Create(c *gin.Context) {
	var input domain.CreateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := h.commandService.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(nethttp.StatusCreated, item)
}
