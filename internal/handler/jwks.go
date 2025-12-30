package handler

import (
	"net/http"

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