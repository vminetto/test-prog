package main

import (
	"bussola/backend/database"
	"bussola/backend/handlers"
	"bussola/backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		protected := api.Group("/")
		protected.Use(middleware.AuthRequired())
		{
			protected.GET("/jobs", handlers.ListJobs)
			protected.POST("/jobs", handlers.CreateJob)
			protected.GET("/my-jobs", handlers.MyJobs)
			protected.POST("/applications", handlers.Apply)
			protected.GET("/my-applications", handlers.MyApplications)
		}
	}

	r.Run(":8080")
}
