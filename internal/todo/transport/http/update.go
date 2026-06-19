package httptransport

import (
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-api-practice/internal/todo/domain"
)

// Update updates fields of a todo item.
//
// @Summary Update todo
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Param input body domain.UpdateRequest true "Fields to update"
// @Success 200 {object} domain.Item
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /todos/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "id must be a number"})
		return
	}

	var input domain.UpdateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := h.commandService.Update(c.Request.Context(), id, input)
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
