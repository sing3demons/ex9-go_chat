package middleware

import (
	"fmt"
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
	violations int
	lastViolation time.Time
	mutex     sync.Mutex
}

// RateLimitConfig holds the configuration for rate limiting
type RateLimitConfig struct {
	RequestsPerMinute int
	BurstSize         int
	KeyFunc           func(*gin.Context) string
	SkipFunc          func(*gin.Context) bool
	MaxViolations     int
	ViolationWindow   time.Duration
	BlockDuration     time.Duration
}

// DefaultRateLimitConfig returns a default rate limit configuration
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerMinute: 60,                // 60 requests per minute
		BurstSize:         10,                // Allow burst of 10 requests
		MaxViolations:     5,                 // Max 5 violations before blocking
		ViolationWindow:   5 * time.Minute,  // Violation window
		BlockDuration:     15 * time.Minute, // Block for 15 minutes after violations
		KeyFunc: func(c *gin.Context) string {
			// Use client IP as the key
			return c.ClientIP()
		},
		SkipFunc: func(c *gin.Context) bool {
			// Skip rate limiting for health checks
			return c.Request.URL.Path == "/health"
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

	// Check if client is currently blocked due to violations
	if rl.violations >= 5 && now.Sub(rl.lastViolation) < 15*time.Minute {
		return false
	}

	// Reset violations if window has passed
	if now.Sub(rl.lastViolation) > 5*time.Minute {
		rl.violations = 0
	}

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

	// Record violation
	rl.violations++
	rl.lastViolation = now
	return false
}

// GetStatus returns the current status of the rate limiter
func (rl *RateLimiter) GetStatus() (tokens int, violations int, blocked bool) {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	blocked = rl.violations >= 5 && now.Sub(rl.lastViolation) < 15*time.Minute

	return rl.tokens, rl.violations, blocked
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(config RateLimitConfig) gin.HandlerFunc {
	limiters := make(map[string]*RateLimiter)
	var mutex sync.RWMutex

	// Calculate refill rate based on requests per minute
	refillRate := time.Minute / time.Duration(config.RequestsPerMinute)

	return func(c *gin.Context) {
		// Skip rate limiting if configured
		if config.SkipFunc != nil && config.SkipFunc(c) {
			c.Next()
			return
		}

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
			tokens, violations, blocked := limiter.GetStatus()
			
			// Add rate limit headers
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.RequestsPerMinute))
			c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", tokens))
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))
			
			if blocked {
				c.Header("X-RateLimit-Blocked", "true")
				c.Header("Retry-After", "900") // 15 minutes
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "Rate limit exceeded - temporarily blocked",
					"message": "Too many violations. Please try again later.",
					"retry_after": 900,
				})
			} else {
				c.Header("X-RateLimit-Violations", fmt.Sprintf("%d", violations))
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "Rate limit exceeded",
					"message": "Too many requests, please try again later",
					"violations": violations,
				})
			}
			c.Abort()
			return
		}

		// Add rate limit headers for successful requests
		tokens, _, _ := limiter.GetStatus()
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.RequestsPerMinute))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", tokens))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Minute).Unix()))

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
		RequestsPerMinute: 5,                 // 5 auth requests per minute
		BurstSize:         2,                 // Allow burst of 2 requests
		MaxViolations:     3,                 // Max 3 violations before blocking
		ViolationWindow:   5 * time.Minute,  // Violation window
		BlockDuration:     30 * time.Minute, // Block for 30 minutes after violations
		KeyFunc: func(c *gin.Context) string {
			return "auth:" + c.ClientIP()
		},
	}
	return RateLimitMiddleware(config)
}

// UserRateLimit creates a rate limit based on authenticated user
func UserRateLimit() gin.HandlerFunc {
	config := RateLimitConfig{
		RequestsPerMinute: 120,               // 120 requests per minute for authenticated users
		BurstSize:         20,                // Allow burst of 20 requests
		MaxViolations:     10,                // Max 10 violations before blocking
		ViolationWindow:   5 * time.Minute,  // Violation window
		BlockDuration:     10 * time.Minute, // Block for 10 minutes after violations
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

// WebSocketRateLimit creates a rate limit for WebSocket connections
func WebSocketRateLimit() gin.HandlerFunc {
	config := RateLimitConfig{
		RequestsPerMinute: 10,                // 10 WebSocket connections per minute
		BurstSize:         3,                 // Allow burst of 3 connections
		MaxViolations:     5,                 // Max 5 violations before blocking
		ViolationWindow:   10 * time.Minute, // Violation window
		BlockDuration:     30 * time.Minute, // Block for 30 minutes after violations
		KeyFunc: func(c *gin.Context) string {
			return "ws:" + c.ClientIP()
		},
	}
	return RateLimitMiddleware(config)
}

// AdminRateLimit creates a rate limit for admin endpoints
func AdminRateLimit() gin.HandlerFunc {
	config := RateLimitConfig{
		RequestsPerMinute: 30,                // 30 admin requests per minute
		BurstSize:         5,                 // Allow burst of 5 requests
		MaxViolations:     3,                 // Max 3 violations before blocking
		ViolationWindow:   5 * time.Minute,  // Violation window
		BlockDuration:     60 * time.Minute, // Block for 60 minutes after violations
		KeyFunc: func(c *gin.Context) string {
			if userID, exists := c.Get("user_id"); exists {
				return "admin:" + userID.(string)
			}
			return "admin_ip:" + c.ClientIP()
		},
	}
	return RateLimitMiddleware(config)
}