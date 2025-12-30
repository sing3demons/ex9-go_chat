package service

import (
	"context"
	"testing"
	"time"

	cacheMemory "chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/pkg/jwt"
)

func TestAuthServiceCacheIntegration(t *testing.T) {
	// Setup
	userRepo := repoMemory.NewUserRepository()
	cacheService := cacheMemory.NewCacheService()
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	authService := NewAuthService(userRepo, cacheService, tokenService)

	ctx := context.Background()

	// Test user registration and login
	registerData := domain.RegisterData{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}

	// Register user
	user, err := authService.Register(ctx, registerData)
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	// Login user
	loginData := domain.LoginData{
		Email:    "test@example.com",
		Password: "password123",
	}

	authResult, err := authService.Login(ctx, loginData)
	if err != nil {
		t.Fatalf("Failed to login user: %v", err)
	}

	// Verify user is in online users set
	isOnline, err := authService.IsUserOnline(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to check if user is online: %v", err)
	}
	if !isOnline {
		t.Error("User should be online after login")
	}

	// Verify user session is cached
	userSessionKey := "user_session:" + user.ID
	cachedData, err := cacheService.HGet(userSessionKey, "data")
	if err != nil {
		t.Fatalf("Failed to get cached user session: %v", err)
	}
	if cachedData == nil {
		t.Error("User session should be cached after login")
	}

	// Test token validation with cache
	validatedUser, err := authService.ValidateToken(ctx, authResult.AccessToken)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}
	if validatedUser.ID != user.ID {
		t.Error("Validated user ID should match original user ID")
	}

	// Test token revocation
	err = authService.RevokeAllTokens(user.ID)
	if err != nil {
		t.Fatalf("Failed to revoke tokens: %v", err)
	}

	// Verify token is now blacklisted
	isBlacklisted, err := authService.IsTokenBlacklisted(ctx, user.ID, time.Now().Unix()-1)
	if err != nil {
		t.Fatalf("Failed to check token blacklist: %v", err)
	}
	if !isBlacklisted {
		t.Error("Token should be blacklisted after revocation")
	}

	// Test logout
	err = authService.Logout(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to logout user: %v", err)
	}

	// Verify user is no longer online
	isOnline, err = authService.IsUserOnline(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to check if user is online after logout: %v", err)
	}
	if isOnline {
		t.Error("User should not be online after logout")
	}

	// Verify user session is removed from cache
	cachedDataAfterLogout, err := cacheService.HGet(userSessionKey, "data")
	if err == nil && cachedDataAfterLogout != nil {
		t.Error("User session should be removed from cache after logout")
	}
}

func TestAuthServicePresenceTracking(t *testing.T) {
	// Setup
	userRepo := repoMemory.NewUserRepository()
	cacheService := cacheMemory.NewCacheService()
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	authService := NewAuthService(userRepo, cacheService, tokenService)

	ctx := context.Background()

	// Create test user
	registerData := domain.RegisterData{
		Email:    "presence@example.com",
		Username: "presenceuser",
		Password: "password123",
	}

	user, err := authService.Register(ctx, registerData)
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	// Test presence update
	err = authService.UpdateUserPresence(ctx, user.ID, true)
	if err != nil {
		t.Fatalf("Failed to update user presence: %v", err)
	}

	// Verify user is online
	isOnline, err := authService.IsUserOnline(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to check if user is online: %v", err)
	}
	if !isOnline {
		t.Error("User should be online after presence update")
	}

	// Get online users list
	onlineUsers, err := authService.GetOnlineUsers(ctx)
	if err != nil {
		t.Fatalf("Failed to get online users: %v", err)
	}

	found := false
	for _, userID := range onlineUsers {
		if userID == user.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("User should be in online users list")
	}

	// Update presence to offline
	err = authService.UpdateUserPresence(ctx, user.ID, false)
	if err != nil {
		t.Fatalf("Failed to update user presence to offline: %v", err)
	}

	// Verify user is offline
	isOnline, err = authService.IsUserOnline(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to check if user is online after offline update: %v", err)
	}
	if isOnline {
		t.Error("User should be offline after presence update")
	}
}