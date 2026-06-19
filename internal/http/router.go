package http

import "github.com/gin-gonic/gin"

func RegisterHealthRoutes(r gin.IRouter) {
	r.GET("/health", healthHandler)
}
