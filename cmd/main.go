package main

import (
	"log"
	"net/http"
	"time"

	"chat-backend/internal/cache"
	cacheMemory "chat-backend/internal/cache/memory"
	cacheRedis "chat-backend/internal/cache/redis"
	"chat-backend/internal/config"
	"chat-backend/internal/handler"
	"chat-backend/internal/middleware"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/internal/service"
	"chat-backend/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize JWKS service
	jwksService := jwt.NewJWKSService()

	// Initialize token service
	tokenService := jwt.NewTokenService(
		jwksService,
		time.Duration(cfg.JWT.AccessTokenExpiry)*time.Minute,
		time.Duration(cfg.JWT.RefreshTokenExpiry)*time.Hour,
	)

	// Initialize cache service
	var cacheService cache.CacheService
	if cfg.Redis.Host != "" {
		// Use Redis cache
		redisCache, err := cacheRedis.NewCacheService(
			cfg.Redis.Host,
			cfg.Redis.Port,
			cfg.Redis.Password,
			cfg.Redis.DB,
		)
		if err != nil {
			log.Printf("Failed to connect to Redis: %v. Falling back to memory cache.", err)
			cacheService = cacheMemory.NewCacheService()
		} else {
			log.Println("Using Redis cache")
			cacheService = redisCache
		}
	} else {
		// Use memory cache
		log.Println("Using memory cache")
		cacheService = cacheMemory.NewCacheService()
	}

	// Initialize repositories (using memory for now)
	userRepo := repoMemory.NewUserRepository()

	// Initialize services
	authService := service.NewAuthService(userRepo, cacheService, tokenService)
	// userService := service.NewUserService(userRepo, cacheService, authService) // TODO: Use when implementing user handlers

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	jwksHandler := handler.NewJWKSHandler(jwksService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Chat Backend is running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// JWKS endpoint
	r.GET("/.well-known/jwks.json", jwksHandler.GetJWKS)

	// Auth routes (public)
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	// Protected auth routes
	authProtected := r.Group("/auth")
	authProtected.Use(authMiddleware.RequireAuth())
	{
		authProtected.POST("/logout", authHandler.Logout)
		authProtected.GET("/profile", authHandler.GetProfile)
		authProtected.POST("/revoke-all", authHandler.RevokeAllTokens)
	}

	// Admin routes (for testing)
	admin := r.Group("/admin")
	// TODO: Add admin authentication middleware
	{
		admin.POST("/rotate-keys", jwksHandler.RotateKeys)
	}

	// Graceful shutdown
	defer func() {
		if err := cacheService.Close(); err != nil {
			log.Printf("Error closing cache service: %v", err)
		}
	}()

	// Start server
	log.Printf("Starting Chat Backend server on :%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
