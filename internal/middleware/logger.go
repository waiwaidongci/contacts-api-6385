package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger records concise request summaries to stdout.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		requestID, _ := c.Get("request_id")
		log.Printf("%v %s %s %d %s", requestID, c.Request.Method, path, c.Writer.Status(), time.Since(start))
	}
}
