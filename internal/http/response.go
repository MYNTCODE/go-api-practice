package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
)

// healthHandler returns application health status.
//
// @Summary Health check
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func healthHandler(c *gin.Context) {
	c.JSON(nethttp.StatusOK, gin.H{"status": "ok"})
}
