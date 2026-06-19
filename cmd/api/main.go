package main

import (
	"github.com/gin-gonic/gin"

	_ "go-api-practice/docs"
	apphttp "go-api-practice/internal/http"
	"go-api-practice/internal/todo/application/command"
	"go-api-practice/internal/todo/application/query"
	"go-api-practice/internal/todo/repository"
	httptransport "go-api-practice/internal/todo/transport/http"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Go API Practice
// @version 1.0
// @description Practice Gin API with a simple Todo CRUD example
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	r := gin.Default()

	todoRepository := repository.NewInMemoryRepository()
	todoHandler := httptransport.NewHandler(
		command.NewService(todoRepository),
		query.NewService(todoRepository),
	)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	apphttp.RegisterHealthRoutes(r)
	httptransport.RegisterRoutes(r, todoHandler)

	r.Run(":8080")
}
