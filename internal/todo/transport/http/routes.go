package httptransport

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler) {
	r.GET("/todos", handler.List)
	r.GET("/todos/:id", handler.GetByID)
	r.POST("/todos", handler.Create)
	r.PUT("/todos/:id", handler.Update)
	r.DELETE("/todos/:id", handler.Delete)
}
