package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mofach/gin-gonic/pkg/response"
)

type clientBucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimit applies an in-memory per-IP token-bucket rate limit.
// rps is the refill rate (requests per second) and burst is the maximum bucket size.
// For multi-instance deployments, swap this with a Redis-backed limiter.
func RateLimit(rps float64, burst int) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		clients = make(map[string]*clientBucket)
	)

	// Periodically evict stale IP entries to prevent unbounded memory growth.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cutoff := time.Now().Add(-10 * time.Minute)
			mu.Lock()
			for ip, b := range clients {
				if b.lastSeen.Before(cutoff) {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	maxTokens := float64(burst)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		b, ok := clients[ip]
		if !ok {
			b = &clientBucket{tokens: maxTokens, lastSeen: now}
			clients[ip] = b
		} else {
			elapsed := now.Sub(b.lastSeen).Seconds()
			b.tokens += elapsed * rps
			if b.tokens > maxTokens {
				b.tokens = maxTokens
			}
			b.lastSeen = now
		}

		allowed := b.tokens >= 1
		if allowed {
			b.tokens--
		}
		mu.Unlock()

		if !allowed {
			response.Send(c, http.StatusTooManyRequests, "too many requests", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
