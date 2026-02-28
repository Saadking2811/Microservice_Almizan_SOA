package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger is a middleware that logs each request with timing and identity info.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		requestID, _ := c.Get(CtxRequestID)
		userID, _ := c.Get(CtxUserID)

		logLevel := "INFO"
		if status >= 500 {
			logLevel = "ERROR"
		} else if status >= 400 {
			logLevel = "WARN"
		}

		log.Printf("[%s] %s %s | %d | %v | rid=%v uid=%v",
			logLevel,
			c.Request.Method,
			c.Request.URL.Path,
			status,
			latency,
			requestID,
			userID,
		)
	}
}

// CORS adds standard CORS headers for development.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, X-User-ID, X-User-Role, X-User-Email, X-Forwarded-By")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Recovery recovers from panics and returns a 500 error.
func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}
