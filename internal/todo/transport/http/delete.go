package httptransport

import (
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-api-practice/internal/todo/domain"
)

// Delete removes a todo by id.
//
// @Summary Delete todo
// @Tags todos
// @Param id path int true "Todo ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /todos/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "id must be a number"})
		return
	}

	err = h.commandService.Delete(c.Request.Context(), id)
	if errors.Is(err, domain.ErrTodoNotFound) {
		c.JSON(nethttp.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	if err != nil {
		c.JSON(nethttp.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Status(nethttp.StatusNoContent)
}
