package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"chat-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	authService *service.AuthService
}

func NewAuthMiddleware(authService *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		token := parts[1]
		
		// Basic token format validation
		if len(token) < 10 || len(token) > 2048 {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token format",
			})
			c.Abort()
			return
		}

		ctx := c.Request.Context()

		// Validate token and get user
		user, err := m.authService.ValidateToken(ctx, token)
		if err != nil {
			// Log suspicious activity
			if strings.Contains(err.Error(), "malformed") {
				// This could be an attack attempt
				c.Header("X-Security-Alert", "malformed-token")
			}
			
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Additional security checks
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not found",
			})
			c.Abort()
			return
		}

		// Check if user account is active (placeholder for future implementation)
		// In a real system, you might check if user is banned, suspended, etc.

		// Set user information in context
		c.Set("user", user)
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Set("auth_time", time.Now())

		c.Next()
	}
}

func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]
		
		// Basic token format validation
		if len(token) < 10 || len(token) > 2048 {
			c.Next()
			return
		}

		ctx := c.Request.Context()

		// Try to validate token and get user
		user, err := m.authService.ValidateToken(ctx, token)
		if err == nil && user != nil {
			// Set user information in context if token is valid
			c.Set("user", user)
			c.Set("user_id", user.ID)
			c.Set("username", user.Username)
			c.Set("auth_time", time.Now())
		}

		c.Next()
	}
}

// RequireRole creates middleware that requires specific user roles
func (m *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First ensure user is authenticated
		m.RequireAuth()(c)
		if c.IsAborted() {
			return
		}

		// For now, we don't have roles in our user model
		// This is a placeholder for future role-based access control
		// In a real implementation, you would check user roles here
		
		c.Next()
	}
}

// AdminOnly creates middleware that requires admin privileges
func (m *AuthMiddleware) AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		token := parts[1]
		ctx := c.Request.Context()

		// Validate token and get user
		user, err := m.authService.ValidateToken(ctx, token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user", user)
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)

		// Check if user has admin privileges
		// For now, we'll use a simple check
		// In a real implementation, you would check if user has admin role
		if user.Username != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Admin privileges required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// TokenRefreshMiddleware handles automatic token refresh
func (m *AuthMiddleware) TokenRefreshMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// This middleware can be used to automatically refresh tokens
		// that are close to expiration
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		// For now, we'll skip the token expiration check
		// In a real implementation, you would parse the JWT token
		// and check its expiration time
		c.Next()
	}
}

// APIKeyAuth provides API key authentication for service-to-service communication
func (m *AuthMiddleware) APIKeyAuth(validAPIKeys []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key required",
			})
			c.Abort()
			return
		}

		// Use constant-time comparison to prevent timing attacks
		keyValid := false
		for _, validKey := range validAPIKeys {
			if subtle.ConstantTimeCompare([]byte(apiKey), []byte(validKey)) == 1 {
				keyValid = true
				break
			}
		}

		if !keyValid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}

		c.Set("api_key_auth", true)
		c.Next()
	}
}
