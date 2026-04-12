package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// ipEntry tracks request count and window start for a single IP.
type ipEntry struct {
	count       int
	windowStart time.Time
	mu          sync.Mutex
}

// RateLimiter holds per-IP state.
type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]*ipEntry
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		entries: make(map[string]*ipEntry),
		limit:   limit,
		window:  window,
	}

	// Background goroutine cleans up stale entries every 5 minutes.
	go func() {
		for range time.Tick(5 * time.Minute) {
			rl.mu.Lock()
			for ip, e := range rl.entries {
				e.mu.Lock()
				if time.Since(e.windowStart) > rl.window {
					delete(rl.entries, ip)
				}
				e.mu.Unlock()
			}
			rl.mu.Unlock()
		}
	}()

	return rl
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		rl.mu.Lock()
		entry, exists := rl.entries[ip]
		if !exists {
			entry = &ipEntry{windowStart: time.Now()}
			rl.entries[ip] = entry
		}
		rl.mu.Unlock()

		entry.mu.Lock()
		defer entry.mu.Unlock()

		if time.Since(entry.windowStart) > rl.window {
			entry.count = 0
			entry.windowStart = time.Now()
		}

		entry.count++

		if entry.count > rl.limit {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests, please try again later",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
