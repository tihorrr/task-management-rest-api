package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		// Use a goroutine to execute the main handler
		done := make(chan bool)
		go func() {
			c.Next()
			done <- true
		}()
		select {
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{"error": "Request Timeout"})
			}
		case <-done:
			// Request completed before timeout
		}
	}
}
