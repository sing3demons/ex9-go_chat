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
	"chat-backend/internal/repository"
	repoMemory "chat-backend/internal/repository/memory"
	repoMongoDB "chat-backend/internal/repository/mongodb"
	"chat-backend/internal/service"
	"chat-backend/internal/websocket"
	"chat-backend/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize cache service first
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

	// Initialize MongoDB database connection
	var db *repoMongoDB.Database
	var err error

	if cfg.Database.MongoURI != "" {
		log.Println("Connecting to MongoDB...")
		db, err = repoMongoDB.NewDatabase(cfg.Database.MongoURI, cfg.Database.DatabaseName)
		if err != nil {
			log.Printf("Failed to connect to MongoDB: %v. Falling back to memory repositories.", err)
			db = nil
		} else {
			log.Println("Successfully connected to MongoDB")
		}
	} else {
		log.Println("No MongoDB URI provided, using memory repositories")
	}

	// Initialize repositories (MongoDB if available, otherwise memory)
	var userRepo repository.UserRepository
	var roomRepo repository.RoomRepository
	var messageRepo repository.MessageRepository
	var signingKeyRepo repository.ISigningKeyRepository

	if db != nil {
		log.Println("Using MongoDB repositories")
		userRepo = repoMongoDB.NewUserRepository(db)
		roomRepo = repoMongoDB.NewRoomRepository(db)
		messageRepo = repoMongoDB.NewMessageRepository(db)
		signingKeyRepo = repoMongoDB.NewSigningKeyRepository(db)
	} else {
		log.Println("Using memory repositories")
		userRepo = repoMemory.NewUserRepository()
		roomRepo = repoMemory.NewRoomRepository()
		messageRepo = repoMemory.NewMessageRepository()
	}

	// Initialize JWKS service with cache
	jwksService := jwt.NewJWKSServices(signingKeyRepo, cacheService)

	// Initialize token service
	tokenService := jwt.NewTokenService(
		jwksService,
		time.Duration(cfg.JWT.AccessTokenExpiry)*time.Minute,
		time.Duration(cfg.JWT.RefreshTokenExpiry)*time.Hour)

	// Initialize services
	authService := service.NewAuthService(userRepo, cacheService, tokenService)
	sessionService := service.NewSessionService(cacheService)
	realtimeService := service.NewRealtimeService(cacheService)
	userService := service.NewUserService(userRepo, cacheService, authService)
	roomService := service.NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)
	messageService := service.NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(messageService, roomService, userService)
	go wsHub.Run() // Start the hub in a goroutine

	// Start background jobs for JWKS key management
	go startJWKSBackgroundJobs(jwksService, cfg)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	jwksHandler := handler.NewJWKSHandler(jwksService)
	userHandler := handler.NewUserHandler(userService)
	roomHandler := handler.NewRoomHandler(roomService)
	messageHandler := handler.NewMessageHandler(messageService)
	wsHandler := handler.NewWebSocketHandler(wsHub, authService, userService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize Gin router
	r := gin.Default()

	// Security headers middleware (must be first)
	r.Use(middleware.APISecurityHeaders())

	// Input validation middleware (with WebSocket exception)
	r.Use(middleware.InputValidation())
	r.Use(middleware.ContentTypeValidation())

	// Host validation (configure allowed hosts) - with WebSocket exception
	allowedHosts := []string{"localhost", "127.0.0.1", "localhost:8080", "127.0.0.1:8080", cfg.Server.Host}
	if len(allowedHosts) > 0 {
		r.Use(middleware.HostValidation(allowedHosts))
	}

	// Enhanced CORS middleware
	corsConfig := middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"}, // Remove wildcard for security
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"X-Token-Refresh-Suggested", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: false,
		MaxAge:           12 * 60 * 60, // 12 hours
	}
	r.Use(middleware.CORSWithConfig(corsConfig))

	// Request logging middleware
	r.Use(middleware.RequestLogging())

	// Global rate limiting (more permissive)
	r.Use(middleware.RateLimit())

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

	// Auth routes (public) - with stricter rate limiting
	auth := r.Group("/auth")
	auth.Use(middleware.AuthRateLimit()) // More restrictive rate limiting for auth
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
	users.Use(middleware.UserRateLimit()) // User-specific rate limiting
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
	rooms.Use(middleware.UserRateLimit()) // User-specific rate limiting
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

		// Message routes within rooms - using same parameter name :id for room
		rooms.POST("/:id/messages", messageHandler.SendMessage)
		rooms.GET("/:id/messages", messageHandler.GetRoomMessages)
		rooms.GET("/:id/messages/cursor", messageHandler.GetRoomMessagesWithCursor)
		rooms.GET("/:id/messages/recent", messageHandler.GetRecentRoomMessages)
		rooms.GET("/:id/messages/search", messageHandler.SearchMessages)
		rooms.GET("/:id/messages/stats", messageHandler.GetMessageStats)
		rooms.POST("/:id/typing", messageHandler.BroadcastTypingIndicator)
	}

	// Message routes (protected)
	messages := r.Group("/messages")
	messages.Use(authMiddleware.RequireAuth())
	messages.Use(middleware.UserRateLimit()) // User-specific rate limiting
	{
		messages.GET("/:id", messageHandler.GetMessage)
		messages.PUT("/:id", messageHandler.UpdateMessage)
		messages.DELETE("/:id", messageHandler.DeleteMessage)
	}

	// WebSocket routes
	ws := r.Group("/ws")
	ws.Use(middleware.WebSocketSecurityHeaders())
	ws.Use(middleware.WebSocketRateLimit())
	{
		ws.GET("/connect", wsHandler.HandleWebSocket)
		ws.GET("/online", wsHandler.GetOnlineUsers)
		ws.GET("/rooms/:id/stats", wsHandler.GetRoomStats)
	}

	// Admin routes (for testing and administration)
	admin := r.Group("/admin")
	admin.Use(authMiddleware.AdminOnly())  // Require admin privileges
	admin.Use(middleware.AdminRateLimit()) // Admin-specific rate limiting
	{
		admin.POST("/rotate-keys", jwksHandler.RotateKeys)
		admin.GET("/key-statistics", jwksHandler.GetKeyStatistics)
		admin.POST("/cleanup-keys", jwksHandler.CleanupOldKeys)
		// Future admin endpoints can be added here
	}

	// Graceful shutdown
	defer func() {
		wsHub.Stop() // Stop the WebSocket hub
		if err := cacheService.Close(); err != nil {
			log.Printf("Error closing cache service: %v", err)
		}
		if db != nil {
			if err := db.Close(); err != nil {
				log.Printf("Error closing MongoDB connection: %v", err)
			}
		}
	}()

	// Start server
	log.Printf("Starting Chat Backend server on :%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// startJWKSBackgroundJobs starts background jobs for JWKS key management
func startJWKSBackgroundJobs(jwksService *jwt.JWKSService, cfg *config.Config) {
	// Key rotation job
	keyRotationTicker := time.NewTicker(time.Duration(cfg.JWT.KeyRotationHours) * time.Hour)
	defer keyRotationTicker.Stop()

	// Key cleanup job (run daily)
	keyCleanupTicker := time.NewTicker(24 * time.Hour)
	defer keyCleanupTicker.Stop()

	log.Printf("Starting JWKS background jobs - Key rotation: every %d hours, Key cleanup: daily", cfg.JWT.KeyRotationHours)

	for {
		select {
		case <-keyRotationTicker.C:
			log.Println("Rotating JWKS keys...")
			if err := jwksService.RotateKeys(); err != nil {
				log.Printf("Failed to rotate JWKS keys: %v", err)
			} else {
				log.Println("JWKS keys rotated successfully")
			}

		case <-keyCleanupTicker.C:
			log.Println("Cleaning up old JWKS keys...")
			maxAge := time.Duration(cfg.JWT.KeyCleanupDays) * 24 * time.Hour
			if err := jwksService.CleanupOldKeys(maxAge); err != nil {
				log.Printf("Failed to cleanup old JWKS keys: %v", err)
			} else {
				log.Printf("Old JWKS keys cleaned up (older than %d days)", cfg.JWT.KeyCleanupDays)
			}
		}
	}
}
