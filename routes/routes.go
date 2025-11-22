package routes

import (
	"gotodo/handlers"
	"gotodo/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Initialize repositories
	todoRepo := repository.NewTodoRepository(db)

	// Initialize handlers
	todoHandler := handlers.NewTodoHandler(todoRepo)

	// API v1 group
	v1 := router.Group("/api/v1")
	{
		// Todo routes
		todos := v1.Group("/todos")
		{
			todos.GET("", todoHandler.GetAllTodos)
			todos.GET("/:id", todoHandler.GetTodoByID)
			todos.POST("", todoHandler.CreateTodo)
			todos.PUT("/:id", todoHandler.UpdateTodo)
			todos.DELETE("/:id", todoHandler.DeleteTodo)
		}
	}

	// Health check route
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
}
