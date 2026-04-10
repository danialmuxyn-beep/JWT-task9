package main

import (
	"todoapi/database"
	"todoapi/handlers"
	"todoapi/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDB()

	r := gin.Default()

	api := r.Group("/todo")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/tasks", handlers.GetTasks)
			protected.POST("/tasks", handlers.CreateTask)
			protected.GET("/tasks/:id", handlers.GetTask)
			protected.PUT("/tasks/:id", handlers.UpdateTask)
			protected.DELETE("/tasks/:id", handlers.DeleteTask)

			protected.GET("/categories", handlers.GetCategories)
			protected.POST("/categories", handlers.CreateCategory)

			protected.GET("/projects", handlers.GetProjects)
			protected.POST("/projects", handlers.CreateProject)

			protected.GET("/notes", handlers.GetNotes)
		}
	}

	r.Run(":8080")
}
