package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/supachai1998/poc-tm/pkg/response"
)

// ErrorHandler catches panics and returns error responses
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				response.InternalError(c, "Internal server error")
				c.Abort()
			}
		}()

		c.Next()
	}
}

// RequestLogger logs HTTP requests
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("[%s] %s %s", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
		log.Printf("[%s] %s - Status: %d", c.Request.Method, c.Request.URL.Path, c.Writer.Status())
	}
}
