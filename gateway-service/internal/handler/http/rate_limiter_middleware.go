package http

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type clientWindow struct {
	count       int
	windowStart time.Time
}

func RateLimitMiddleware(limitPerMinute int) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		clients = make(map[string]*clientWindow)
		window  = time.Minute
	)

	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions || c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		now := time.Now()
		ip := c.ClientIP()

		mu.Lock()
		entry, exists := clients[ip]
		if !exists {
			entry = &clientWindow{windowStart: now}
			clients[ip] = entry
		}

		if now.Sub(entry.windowStart) >= window {
			entry.count = 0
			entry.windowStart = now
		}

		if entry.count >= limitPerMinute {
			retryAfter := int((window - now.Sub(entry.windowStart)).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()

			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		entry.count++
		mu.Unlock()

		c.Next()
	}
}
