package middleware

import (
	"net/http"
	"rplibrary/models"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")

		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		if role.(string) != string(models.RoleAdmin) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User is not an admin"})
			c.Abort()
			return
		}

		c.Next()
	}
}
