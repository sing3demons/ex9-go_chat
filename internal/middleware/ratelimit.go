package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter represents a rate limiter for a specific client
type RateLimiter struct {
	tokens    int
	maxTokens int
	refillRate time.Duration
	lastRefill time.Time
	mutex     sync.Mutex
}

// RateLimitConfig holds the configuration for rate limiting
type RateLimitConfig struct {
	RequestsPerMinute int
	BurstSize         int
	KeyFunc           func(*gin.Context) string
}

// DefaultRateLimitConfig returns a default rate limit configuration
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerMinute: 60,  // 60 requests per minute
		BurstSize:         10,  // Allow burst of 10 requests
		KeyFunc: func(c *gin.Context) string {
			// Use client IP as the key
			return c.ClientIP()
		},
	}
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxTokens int, refillRate time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request should be allowed
func (rl *RateLimiter) Allow() bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)

	// Refill tokens based on elapsed time
	tokensToAdd := int(elapsed / rl.refillRate)
	if tokensToAdd > 0 {
		rl.tokens += tokensToAdd
		if rl.tokens > rl.maxTokens {
			rl.tokens = rl.maxTokens
		}
		rl.lastRefill = now
	}

	// Check if we have tokens available
	if rl.tokens > 0 {
		rl.tokens--
		return true
	}

	return false
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(config RateLimitConfig) gin.HandlerFunc {
	limiters := make(map[string]*RateLimiter)
	var mutex sync.RWMutex

	// Calculate refill rate based on requests per minute
	refillRate := time.Minute / time.Duration(config.RequestsPerMinute)

	return func(c *gin.Context) {
		key := config.KeyFunc(c)

		mutex.RLock()
		limiter, exists := limiters[key]
		mutex.RUnlock()

		if !exists {
			mutex.Lock()
			// Double-check after acquiring write lock
			limiter, exists = limiters[key]
			if !exists {
				limiter = NewRateLimiter(config.BurstSize, refillRate)
				limiters[key] = limiter
			}
			mutex.Unlock()
		}

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests, please try again later",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimit creates a rate limiting middleware with default configuration
func RateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(DefaultRateLimitConfig())
}

// AuthRateLimit creates a more restrictive rate limit for authentication endpoints
func AuthRateLimit() gin.HandlerFunc {
	config := RateLimitConfig{
		RequestsPerMinute: 10, // 10 auth requests per minute
		BurstSize:         3,  // Allow burst of 3 requests
		KeyFunc: func(c *gin.Context) string {
			return c.ClientIP()
		},
	}
	return RateLimitMiddleware(config)
}

// UserRateLimit creates a rate limit based on authenticated user
func UserRateLimit() gin.HandlerFunc {
	config := RateLimitConfig{
		RequestsPerMinute: 120, // 120 requests per minute for authenticated users
		BurstSize:         20,  // Allow burst of 20 requests
		KeyFunc: func(c *gin.Context) string {
			// Use user ID if available, otherwise fall back to IP
			if userID, exists := c.Get("user_id"); exists {
				return "user:" + userID.(string)
			}
			return "ip:" + c.ClientIP()
		},
	}
	return RateLimitMiddleware(config)
}