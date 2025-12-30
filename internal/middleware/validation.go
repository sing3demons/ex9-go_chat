package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// ValidationConfig holds validation configuration
type ValidationConfig struct {
	MaxRequestSize    int64
	AllowedMethods    []string
	BlockedUserAgents []string
	RequiredHeaders   []string
}

// DefaultValidationConfig returns default validation configuration
func DefaultValidationConfig() ValidationConfig {
	return ValidationConfig{
		MaxRequestSize: 1024 * 1024, // 1MB
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		BlockedUserAgents: []string{
			"python-requests", "bot", "crawler", "spider", "scanner", "exploit",
		},
		RequiredHeaders: []string{"User-Agent"},
	}
}

// InputValidation middleware provides comprehensive input validation
func InputValidation() gin.HandlerFunc {
	return InputValidationWithConfig(DefaultValidationConfig())
}

// InputValidationWithConfig creates input validation middleware with custom config
func InputValidationWithConfig(config ValidationConfig) gin.HandlerFunc {
	// Compile regex patterns for efficiency
	sqlInjectionPattern := regexp.MustCompile(`(?i)(union|select|insert|update|delete|drop|create|alter|exec|script|javascript|vbscript|onload|onerror|onclick)`)
	xssPattern := regexp.MustCompile(`(?i)(<script|javascript:|vbscript:|onload=|onerror=|onclick=|<iframe|<object|<embed)`)
	
	return func(c *gin.Context) {
		// Skip input validation for WebSocket endpoints
		if strings.HasPrefix(c.Request.URL.Path, "/ws/") {
			c.Next()
			return
		}
		
		// Check request size
		if c.Request.ContentLength > config.MaxRequestSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "Request body too large",
			})
			c.Abort()
			return
		}

		// Check HTTP method
		methodAllowed := false
		for _, method := range config.AllowedMethods {
			if c.Request.Method == method {
				methodAllowed = true
				break
			}
		}
		if !methodAllowed {
			c.JSON(http.StatusMethodNotAllowed, gin.H{
				"error": "Method not allowed",
			})
			c.Abort()
			return
		}

		// Check User-Agent for suspicious patterns
		userAgent := c.GetHeader("User-Agent")
		if userAgent == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "User-Agent header required",
			})
			c.Abort()
			return
		}

		// Block suspicious user agents
		userAgentLower := strings.ToLower(userAgent)
		for _, blocked := range config.BlockedUserAgents {
			if strings.Contains(userAgentLower, strings.ToLower(blocked)) {
				c.JSON(http.StatusForbidden, gin.H{
					"error": "Access denied",
				})
				c.Abort()
				return
			}
		}

		// Check required headers
		for _, header := range config.RequiredHeaders {
			if c.GetHeader(header) == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Required header missing: " + header,
				})
				c.Abort()
				return
			}
		}

		// Validate query parameters for injection attacks
		for key, values := range c.Request.URL.Query() {
			for _, value := range values {
				if sqlInjectionPattern.MatchString(value) {
					c.JSON(http.StatusBadRequest, gin.H{
						"error": "Invalid characters in query parameter: " + key,
					})
					c.Abort()
					return
				}
				if xssPattern.MatchString(value) {
					c.JSON(http.StatusBadRequest, gin.H{
						"error": "Invalid characters in query parameter: " + key,
					})
					c.Abort()
					return
				}
			}
		}

		// Validate path parameters
		if sqlInjectionPattern.MatchString(c.Request.URL.Path) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid characters in URL path",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ContentTypeValidation ensures proper content types for API endpoints
func ContentTypeValidation() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only validate content type for requests with body
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")
			
			// Allow JSON and form data
			if !strings.Contains(contentType, "application/json") && 
			   !strings.Contains(contentType, "application/x-www-form-urlencoded") &&
			   !strings.Contains(contentType, "multipart/form-data") {
				c.JSON(http.StatusUnsupportedMediaType, gin.H{
					"error": "Unsupported content type",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// HostValidation validates the Host header to prevent host header injection
func HostValidation(allowedHosts []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip host validation for WebSocket endpoints
		if strings.HasPrefix(c.Request.URL.Path, "/ws/") {
			c.Next()
			return
		}
		
		host := c.Request.Host // Use c.Request.Host instead of c.GetHeader("Host")
		
		if host == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Host header required",
			})
			c.Abort()
			return
		}

		// Check if host is in allowed list
		hostAllowed := false
		for _, allowedHost := range allowedHosts {
			if host == allowedHost || strings.HasSuffix(host, "."+allowedHost) {
				hostAllowed = true
				break
			}
		}

		if !hostAllowed {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid host header",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}