package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/supachai1998/poc-tm/pkg/response"
)

// APIKeyAuth validates API key from Authorization header
func APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			response.Unauthorized(c, "Missing API key")
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.Unauthorized(c, "Invalid authorization format. Use 'Bearer <token>'")
			c.Abort()
			return
		}

		apiKey := strings.TrimPrefix(authHeader, "Bearer ")
		if !validateAPIKey(apiKey) {
			response.Unauthorized(c, "Invalid API key")
			c.Abort()
			return
		}

		c.Next()
	}
}

// validateAPIKey checks if the API key is valid
func validateAPIKey(key string) bool {
	// For MVP, use environment variable
	validKey := os.Getenv("API_KEY")
	if validKey == "" {
		validKey = "dev-api-key-12345" // Default for development
	}

	return key == validKey
}
