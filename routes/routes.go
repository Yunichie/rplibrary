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
		protected.GET("books", handlers.GetAllBooks)
		protected.GET("books/:id", handlers.GetBookByID)

		protected.POST("loans", handlers.BorrowBook)
		protected.GET("loans", handlers.GetMyLoans)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.POST("/books", handlers.CreateBook)
		admin.PUT("/books/:id", handlers.UpdateBook)
		admin.DELETE("/books/:id", handlers.DeleteBook)

		admin.GET("/loans", handlers.GetAllLoans)
		admin.POST("/loans/:id/return", handlers.ReturnBook)
	}
}
