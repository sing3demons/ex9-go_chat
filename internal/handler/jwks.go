package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"chat-backend/pkg/jwt"
	"github.com/gin-gonic/gin"
)

type JWKSHandler struct {
	jwksService *jwt.JWKSService
}

func NewJWKSHandler(jwksService *jwt.JWKSService) *JWKSHandler {
	return &JWKSHandler{
		jwksService: jwksService,
	}
}

func (h *JWKSHandler) GetJWKS(c *gin.Context) {
	// Get public keys in JWKS format
	jwks, err := h.jwksService.GetPublicKeys()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get public keys",
		})
		return
	}

	// Set appropriate headers for JWKS
	c.Header("Content-Type", "application/json")
	c.Header("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	
	c.JSON(http.StatusOK, jwks)
}

func (h *JWKSHandler) RotateKeys(c *gin.Context) {
	// This endpoint should be protected and only accessible by admins
	// For now, we'll implement it without authentication for testing
	
	if err := h.jwksService.RotateKeys(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to rotate keys",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Keys rotated successfully",
		"new_key_id": h.jwksService.GetCurrentKeyID(),
	})
}

func (h *JWKSHandler) GetKeyStatistics(c *gin.Context) {
	// Get key statistics
	stats, err := h.jwksService.GetKeyStatistics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get key statistics",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statistics": stats,
	})
}

func (h *JWKSHandler) CleanupOldKeys(c *gin.Context) {
	// Get max age from query parameter (default 7 days)
	maxAgeDays := 7
	if days := c.Query("max_age_days"); days != "" {
		if parsedDays, err := strconv.Atoi(days); err == nil && parsedDays > 0 {
			maxAgeDays = parsedDays
		}
	}

	maxAge := time.Duration(maxAgeDays) * 24 * time.Hour
	
	if err := h.jwksService.CleanupOldKeys(maxAge); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to cleanup old keys",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Old keys cleaned up (older than %d days)", maxAgeDays),
	})
}