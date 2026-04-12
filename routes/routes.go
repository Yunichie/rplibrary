package routes

import (
	"rplibrary/handlers"
	"rplibrary/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	authLimiter := middleware.NewRateLimiter(10, time.Minute)

	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.Use(authLimiter.Middleware())
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/register", handlers.Register)
	}

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("books", handlers.GetAllBooks)
		protected.GET("books/:id", handlers.GetBookByID)

		protected.GET("tags", handlers.GetAllTags)

		protected.POST("loans", handlers.BorrowBook)
		protected.GET("loans", handlers.GetMyLoans)

		protected.GET("users/me", handlers.GetMe)
		protected.PUT("users/avatar", handlers.UploadAvatar)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.POST("/books", handlers.CreateBook)
		admin.PUT("/books/:id", handlers.UpdateBook)
		admin.DELETE("/books/:id", handlers.DeleteBook)

		admin.POST("/tags", handlers.CreateTag)
		admin.PUT("/tags/:id", handlers.UpdateTag)
		admin.DELETE("/tags/:id", handlers.DeleteTag)

		admin.GET("/loans", handlers.GetAllLoans)
		admin.POST("/loans/:id/return", handlers.ReturnBook)
	}
}
