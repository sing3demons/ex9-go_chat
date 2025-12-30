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

func TestUserService(t *testing.T) {
	// Setup
	userRepo := repoMemory.NewUserRepository()
	cacheService := cacheMemory.NewCacheService()
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	authService := NewAuthService(userRepo, cacheService, tokenService)
	userService := NewUserService(userRepo, cacheService, authService)

	ctx := context.Background()

	// Create test user
	registerData := domain.RegisterData{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}

	user, err := authService.Register(ctx, registerData)
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	t.Run("GetProfile", func(t *testing.T) {
		profile, err := userService.GetProfile(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to get profile: %v", err)
		}

		if profile.ID != user.ID {
			t.Errorf("Expected user ID %s, got %s", user.ID, profile.ID)
		}
		if profile.Username != user.Username {
			t.Errorf("Expected username %s, got %s", user.Username, profile.Username)
		}
		if profile.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, profile.Email)
		}
		if profile.PasswordHash != "" {
			t.Error("Password hash should be empty in profile response")
		}
	})

	t.Run("UpdateProfile", func(t *testing.T) {
		newUsername := "updateduser"
		updates := domain.UserUpdates{
			Username: &newUsername,
		}

		updatedUser, err := userService.UpdateProfile(ctx, user.ID, updates)
		if err != nil {
			t.Fatalf("Failed to update profile: %v", err)
		}

		if updatedUser.Username != newUsername {
			t.Errorf("Expected username %s, got %s", newUsername, updatedUser.Username)
		}

		// Verify the update persisted
		profile, err := userService.GetProfile(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to get updated profile: %v", err)
		}

		if profile.Username != newUsername {
			t.Errorf("Expected persisted username %s, got %s", newUsername, profile.Username)
		}
	})

	t.Run("SetOnlineStatus", func(t *testing.T) {
		// Set user online
		err := userService.SetOnlineStatus(ctx, user.ID, true)
		if err != nil {
			t.Fatalf("Failed to set user online: %v", err)
		}

		// Check if user is online
		isOnline, err := userService.IsUserOnline(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to check if user is online: %v", err)
		}

		if !isOnline {
			t.Error("User should be online")
		}

		// Set user offline
		err = userService.SetOnlineStatus(ctx, user.ID, false)
		if err != nil {
			t.Fatalf("Failed to set user offline: %v", err)
		}

		// Check if user is offline
		isOnline, err = userService.IsUserOnline(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to check if user is offline: %v", err)
		}

		if isOnline {
			t.Error("User should be offline")
		}
	})

	t.Run("GetOnlineUsers", func(t *testing.T) {
		// Set user online
		err := userService.SetOnlineStatus(ctx, user.ID, true)
		if err != nil {
			t.Fatalf("Failed to set user online: %v", err)
		}

		// Get online users
		onlineUsers, err := userService.GetOnlineUsers(ctx)
		if err != nil {
			t.Fatalf("Failed to get online users: %v", err)
		}

		found := false
		for _, onlineUser := range onlineUsers {
			if onlineUser.ID == user.ID {
				found = true
				break
			}
		}

		if !found {
			t.Error("User should be in online users list")
		}
	})

	t.Run("GetUserStats", func(t *testing.T) {
		stats, err := userService.GetUserStats(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to get user stats: %v", err)
		}

		if stats["user_id"] != user.ID {
			t.Errorf("Expected user_id %s, got %v", user.ID, stats["user_id"])
		}

		// Note: username might have been updated in previous test
		if stats["username"] == "" {
			t.Error("Username should not be empty")
		}

		if _, exists := stats["member_since"]; !exists {
			t.Error("Stats should include member_since")
		}

		if _, exists := stats["is_online"]; !exists {
			t.Error("Stats should include is_online")
		}
	})

	t.Run("UpdateLastSeen", func(t *testing.T) {
		// Get current last seen
		profile, err := userService.GetProfile(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to get profile: %v", err)
		}
		oldLastSeen := profile.LastSeen

		// Wait a bit to ensure timestamp difference
		time.Sleep(10 * time.Millisecond)

		// Update last seen
		err = userService.UpdateLastSeen(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to update last seen: %v", err)
		}

		// Verify last seen was updated
		updatedProfile, err := userService.GetProfile(ctx, user.ID)
		if err != nil {
			t.Fatalf("Failed to get updated profile: %v", err)
		}

		if !updatedProfile.LastSeen.After(oldLastSeen) {
			t.Error("Last seen should be updated to a more recent time")
		}
	})

	t.Run("GetUsersByIDs", func(t *testing.T) {
		// Create another test user
		registerData2 := domain.RegisterData{
			Email:    "test2@example.com",
			Username: "testuser2",
			Password: "password123",
		}

		user2, err := authService.Register(ctx, registerData2)
		if err != nil {
			t.Fatalf("Failed to register second user: %v", err)
		}

		// Get users by IDs
		users, err := userService.GetUsersByIDs(ctx, []string{user.ID, user2.ID})
		if err != nil {
			t.Fatalf("Failed to get users by IDs: %v", err)
		}

		if len(users) != 2 {
			t.Errorf("Expected 2 users, got %d", len(users))
		}

		// Verify both users are returned
		userIDs := make(map[string]bool)
		for _, u := range users {
			userIDs[u.ID] = true
		}

		if !userIDs[user.ID] {
			t.Error("First user should be in results")
		}
		if !userIDs[user2.ID] {
			t.Error("Second user should be in results")
		}
	})
}