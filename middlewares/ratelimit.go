package middlewares

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	windowStart time.Time
	requests    int
}

// RateLimit applies a fixed-window request limit per client IP.
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	if maxRequests <= 0 {
		maxRequests = 60
	}
	if window <= 0 {
		window = time.Minute
	}

	var mu sync.Mutex
	clients := make(map[string]rateLimitEntry)
	lastCleanup := time.Now()

	return func(c *gin.Context) {
		now := time.Now()
		clientIP := c.ClientIP()
		if clientIP == "" {
			clientIP = "unknown"
		}

		mu.Lock()
		if now.Sub(lastCleanup) >= window {
			for ip, entry := range clients {
				if now.Sub(entry.windowStart) >= window {
					delete(clients, ip)
				}
			}
			lastCleanup = now
		}

		entry := clients[clientIP]
		if entry.windowStart.IsZero() || now.Sub(entry.windowStart) >= window {
			entry = rateLimitEntry{windowStart: now}
		}
		if entry.requests >= maxRequests {
			retryAfter := int(time.Until(entry.windowStart.Add(window)).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Terlalu banyak request, coba lagi nanti"})
			return
		}

		entry.requests++
		clients[clientIP] = entry
		mu.Unlock()
		c.Next()
	}
}
