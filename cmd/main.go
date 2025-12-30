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
	roomRepo := repoMemory.NewRoomRepository()
	messageRepo := repoMemory.NewMessageRepository()

	// Initialize services
	authService := service.NewAuthService(userRepo, cacheService, tokenService)
	sessionService := service.NewSessionService(cacheService)
	realtimeService := service.NewRealtimeService(cacheService)
	userService := service.NewUserService(userRepo, cacheService, authService)
	roomService := service.NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)
	// messageService will be used in task 7.3 for message handlers
	_ = service.NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	jwksHandler := handler.NewJWKSHandler(jwksService)
	userHandler := handler.NewUserHandler(userService)
	roomHandler := handler.NewRoomHandler(roomService)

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

	// User routes (protected)
	users := r.Group("/users")
	users.Use(authMiddleware.RequireAuth())
	{
		users.GET("/profile", userHandler.GetProfile)
		users.PUT("/profile", userHandler.UpdateProfile)
		users.GET("/online", userHandler.GetOnlineUsers)
		users.PUT("/status", userHandler.UpdateOnlineStatus)
		users.PUT("/last-seen", userHandler.UpdateLastSeen)
		users.GET("/:id", userHandler.GetUserByID)
		users.GET("/:id/stats", userHandler.GetUserStats)
	}

	// Room routes (protected)
	rooms := r.Group("/rooms")
	rooms.Use(authMiddleware.RequireAuth())
	{
		rooms.POST("/", roomHandler.CreateRoom)
		rooms.GET("/", roomHandler.GetUserRooms)
		rooms.GET("/:id", roomHandler.GetRoom)
		rooms.PUT("/:id", roomHandler.UpdateRoom)
		rooms.DELETE("/:id", roomHandler.DeleteRoom)
		rooms.POST("/:id/join", roomHandler.JoinRoom)
		rooms.POST("/:id/leave", roomHandler.LeaveRoom)
		rooms.GET("/:id/participants", roomHandler.GetRoomParticipants)
		rooms.POST("/:id/kick", roomHandler.KickUser)
		rooms.POST("/:id/mute", roomHandler.MuteRoom)
		rooms.POST("/:id/unmute", roomHandler.UnmuteRoom)
		rooms.POST("/:id/promote", roomHandler.PromoteToModerator)
		rooms.POST("/:id/demote", roomHandler.DemoteFromModerator)
		rooms.GET("/:id/stats", roomHandler.GetRoomStats)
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
