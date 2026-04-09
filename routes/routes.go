package routes

import (
	"rplibrary/handlers"
	"rplibrary/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/register", handlers.Register)
	}

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/books", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "books placeholder"})
		})
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.GET("/books", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "admin books placeholder"})
		})
	}
}
