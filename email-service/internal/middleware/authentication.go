package middleware

import (
	"net/http"

	"email-service/internal/config"

	"github.com/gin-gonic/gin"
)

// APIAuthMiddleware checks for a valid API key in request headers
func APIAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-KEY")
		expectedKey := config.AppConfig.Auth.APIKey // Use config instead of os.Getenv

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized. Missing X-API-KEY header.",
			})
			c.Abort()
			return
		}

		if apiKey != expectedKey {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized. Invalid API key.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
