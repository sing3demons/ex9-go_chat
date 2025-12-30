package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityConfig holds security middleware configuration
type SecurityConfig struct {
	ContentTypeNosniff         bool
	XFrameOptions              string
	XSSProtection              string
	ContentSecurityPolicy      string
	ReferrerPolicy             string
	PermissionsPolicy          string
	StrictTransportSecurity    string
	ExpectCertificateTransparency bool
	CrossOriginEmbedderPolicy  string
	CrossOriginOpenerPolicy    string
	CrossOriginResourcePolicy  string
}

// DefaultSecurityConfig returns default security configuration
func DefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		ContentTypeNosniff:            true,
		XFrameOptions:                 "DENY",
		XSSProtection:                 "1; mode=block",
		ContentSecurityPolicy:         "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; connect-src 'self' ws: wss:; font-src 'self'; object-src 'none'; media-src 'self'; frame-src 'none';",
		ReferrerPolicy:                "strict-origin-when-cross-origin",
		PermissionsPolicy:             "geolocation=(), microphone=(), camera=(), payment=(), usb=(), magnetometer=(), gyroscope=(), speaker=()",
		StrictTransportSecurity:       "max-age=31536000; includeSubDomains; preload",
		ExpectCertificateTransparency: true,
		CrossOriginEmbedderPolicy:     "require-corp",
		CrossOriginOpenerPolicy:       "same-origin",
		CrossOriginResourcePolicy:     "same-origin",
	}
}

// SecurityHeaders middleware adds security headers to responses
func SecurityHeaders() gin.HandlerFunc {
	return SecurityHeadersWithConfig(DefaultSecurityConfig())
}

// SecurityHeadersWithConfig creates security headers middleware with custom config
func SecurityHeadersWithConfig(config SecurityConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// X-Content-Type-Options
		if config.ContentTypeNosniff {
			c.Header("X-Content-Type-Options", "nosniff")
		}

		// X-Frame-Options
		if config.XFrameOptions != "" {
			c.Header("X-Frame-Options", config.XFrameOptions)
		}

		// X-XSS-Protection
		if config.XSSProtection != "" {
			c.Header("X-XSS-Protection", config.XSSProtection)
		}

		// Content-Security-Policy
		if config.ContentSecurityPolicy != "" {
			c.Header("Content-Security-Policy", config.ContentSecurityPolicy)
		}

		// Referrer-Policy
		if config.ReferrerPolicy != "" {
			c.Header("Referrer-Policy", config.ReferrerPolicy)
		}

		// Permissions-Policy
		if config.PermissionsPolicy != "" {
			c.Header("Permissions-Policy", config.PermissionsPolicy)
		}

		// Strict-Transport-Security (HSTS)
		if config.StrictTransportSecurity != "" {
			c.Header("Strict-Transport-Security", config.StrictTransportSecurity)
		}

		// Expect-CT (Certificate Transparency)
		if config.ExpectCertificateTransparency {
			c.Header("Expect-CT", "max-age=86400, enforce")
		}

		// Cross-Origin-Embedder-Policy
		if config.CrossOriginEmbedderPolicy != "" {
			c.Header("Cross-Origin-Embedder-Policy", config.CrossOriginEmbedderPolicy)
		}

		// Cross-Origin-Opener-Policy
		if config.CrossOriginOpenerPolicy != "" {
			c.Header("Cross-Origin-Opener-Policy", config.CrossOriginOpenerPolicy)
		}

		// Cross-Origin-Resource-Policy
		if config.CrossOriginResourcePolicy != "" {
			c.Header("Cross-Origin-Resource-Policy", config.CrossOriginResourcePolicy)
		}

		// Remove server information
		c.Header("Server", "")
		
		// Add custom security headers
		c.Header("X-Powered-By", "")
		c.Header("X-DNS-Prefetch-Control", "off")
		c.Header("X-Download-Options", "noopen")

		c.Next()
	}
}

// APISecurityHeaders provides security headers suitable for API endpoints
func APISecurityHeaders() gin.HandlerFunc {
	config := SecurityConfig{
		ContentTypeNosniff:            true,
		XFrameOptions:                 "DENY",
		XSSProtection:                 "1; mode=block",
		ContentSecurityPolicy:         "default-src 'none'; frame-ancestors 'none';", // More restrictive for API
		ReferrerPolicy:                "no-referrer",
		PermissionsPolicy:             "geolocation=(), microphone=(), camera=(), payment=(), usb=(), magnetometer=(), gyroscope=(), speaker=(), fullscreen=(), sync-xhr=()",
		StrictTransportSecurity:       "max-age=31536000; includeSubDomains; preload",
		ExpectCertificateTransparency: true,
		CrossOriginEmbedderPolicy:     "require-corp",
		CrossOriginOpenerPolicy:       "same-origin",
		CrossOriginResourcePolicy:     "same-origin",
	}
	return SecurityHeadersWithConfig(config)
}

// WebSocketSecurityHeaders provides security headers for WebSocket endpoints
func WebSocketSecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Basic security headers for WebSocket upgrade
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Server", "")
		c.Header("X-Powered-By", "")
		
		c.Next()
	}
}