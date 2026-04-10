package main

import (
	"ecohub/database"
	"ecohub/handlers"
	"ecohub/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDB()

	r := gin.Default()

	api := r.Group("/ecohub")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/beketter", handlers.GetPoints)
			protected.POST("/beketter", handlers.CreatePoint)
			protected.GET("/beketter/:id", handlers.GetPoint)
			protected.PUT("/beketter/:id", handlers.UpdatePoint)
			protected.DELETE("/beketter/:id", handlers.DeletePoint)

			protected.GET("/shagymdar", handlers.GetShagymdar)
			protected.POST("/shagymdar", handlers.CreateShagym)

			protected.GET("/iscaralar", handlers.GetIscaralar)
			protected.POST("/iscaralar", handlers.CreateIscara)

			protected.GET("/janalyqtar", handlers.GetNews)
		}
	}

	r.Run(":8080")
}
