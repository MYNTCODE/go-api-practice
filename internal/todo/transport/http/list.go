package httptransport

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
)

// List returns every todo item.
//
// @Summary List todos
// @Tags todos
// @Produce json
// @Success 200 {array} domain.Item
// @Router /todos [get]
func (h *Handler) List(c *gin.Context) {
	items, err := h.queryService.List(c.Request.Context())
	if err != nil {
		c.JSON(nethttp.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(nethttp.StatusOK, items)
}
