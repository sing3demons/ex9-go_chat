package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingConfig holds logging middleware configuration
type LoggingConfig struct {
	SkipPaths []string
	LogBody   bool
}

// DefaultLoggingConfig returns default logging configuration
func DefaultLoggingConfig() LoggingConfig {
	return LoggingConfig{
		SkipPaths: []string{"/health", "/.well-known/jwks.json"},
		LogBody:   false, // Don't log request bodies by default for security
	}
}

// RequestLogging creates a custom logging middleware
func RequestLogging() gin.HandlerFunc {
	return RequestLoggingWithConfig(DefaultLoggingConfig())
}

// RequestLoggingWithConfig creates logging middleware with custom config
func RequestLoggingWithConfig(config LoggingConfig) gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			// Skip logging for specified paths
			for _, path := range config.SkipPaths {
				if param.Path == path {
					return ""
				}
			}

			var statusColor, methodColor, resetColor string
			if param.IsOutputColor() {
				statusColor = param.StatusCodeColor()
				methodColor = param.MethodColor()
				resetColor = param.ResetColor()
			}

			if param.Latency > time.Minute {
				param.Latency = param.Latency.Truncate(time.Second)
			}

			// Enhanced log format with more details
			return fmt.Sprintf("[GIN] %v |%s %3d %s| %13v | %15s |%s %-7s %s %#v\n",
				param.TimeStamp.Format("2006/01/02 - 15:04:05"),
				statusColor, param.StatusCode, resetColor,
				param.Latency,
				param.ClientIP,
				methodColor, param.Method, resetColor,
				param.Path,
			)
		},
		Output:    gin.DefaultWriter,
		SkipPaths: config.SkipPaths,
	})
}

// StructuredLogging creates a structured logging middleware for production
func StructuredLogging() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Create structured log entry
		logEntry := map[string]interface{}{
			"timestamp":   param.TimeStamp.Format(time.RFC3339),
			"status":      param.StatusCode,
			"latency":     param.Latency.String(),
			"client_ip":   param.ClientIP,
			"method":      param.Method,
			"path":        param.Path,
			"user_agent":  param.Request.UserAgent(),
		}

		if param.ErrorMessage != "" {
			logEntry["error"] = param.ErrorMessage
		}

		// In a real application, you would use a structured logger like logrus or zap
		// For now, we'll format it as a simple string
		return fmt.Sprintf("[STRUCTURED] %+v\n", logEntry)
	})
}