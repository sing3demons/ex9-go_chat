package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
)

type UserService struct {
	userRepo     repository.UserRepository
	cacheService cache.CacheService
	authService  *AuthService
}

func NewUserService(
	userRepo repository.UserRepository,
	cacheService cache.CacheService,
	authService *AuthService,
) *UserService {
	return &UserService{
		userRepo:     userRepo,
		cacheService: cacheService,
		authService:  authService,
	}
}

// GetProfile retrieves a user's profile by ID
func (s *UserService) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	// Try to get from cache first
	userCacheKey := fmt.Sprintf("user_profile:%s", userID)
	if cachedData, err := s.cacheService.Get(userCacheKey); err == nil {
		if userData, ok := cachedData.(map[string]interface{}); ok {
			user := &domain.User{
				ID:       userData["id"].(string),
				Username: userData["username"].(string),
				Email:    userData["email"].(string),
				IsOnline: userData["is_online"].(bool),
			}
			
			// Parse timestamps
			if createdAt, ok := userData["created_at"].(int64); ok {
				user.CreatedAt = time.Unix(createdAt, 0)
			}
			if lastSeen, ok := userData["last_seen"].(int64); ok {
				user.LastSeen = time.Unix(lastSeen, 0)
			}
			
			return user, nil
		}
	}

	// Get from database if not in cache
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	// Update cache with fresh data (cache for 5 minutes)
	s.cacheUserProfile(userID, user, 5*time.Minute)

	return user, nil
}

// UpdateProfile updates a user's profile information
func (s *UserService) UpdateProfile(ctx context.Context, userID string, updates domain.UserUpdates) (*domain.User, error) {
	// Get current user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Apply updates
	if updates.Username != nil {
		user.Username = *updates.Username
	}
	if updates.Email != nil {
		user.Email = *updates.Email
	}

	// Save to database
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	// Update cache
	s.updateUserCache(userID, user)

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// GetUsersByIDs retrieves multiple users by their IDs
func (s *UserService) GetUsersByIDs(ctx context.Context, userIDs []string) ([]*domain.User, error) {
	users := make([]*domain.User, 0, len(userIDs))

	for _, userID := range userIDs {
		user, err := s.GetProfile(ctx, userID)
		if err != nil {
			// Log error but continue with other users
			fmt.Printf("Warning: failed to get user %s: %v\n", userID, err)
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

// SearchUsers searches for users by username or email
func (s *UserService) SearchUsers(ctx context.Context, query string, limit int) ([]*domain.User, error) {
	// For now, we'll implement a simple search by username
	// In a production system, you might want to use a search engine like Elasticsearch
	
	// This is a placeholder implementation - you would need to add a search method to the repository
	// For now, we'll return an empty slice
	return []*domain.User{}, nil
}

// SetOnlineStatus updates a user's online status
func (s *UserService) SetOnlineStatus(ctx context.Context, userID string, isOnline bool) error {
	// Update in database
	if err := s.userRepo.SetOnlineStatus(ctx, userID, isOnline); err != nil {
		return fmt.Errorf("failed to update online status in database: %w", err)
	}

	// Update in cache using auth service
	if err := s.authService.UpdateUserPresence(ctx, userID, isOnline); err != nil {
		fmt.Printf("Warning: failed to update presence in cache: %v\n", err)
	}

	return nil
}

// GetOnlineUsers returns a list of currently online users
func (s *UserService) GetOnlineUsers(ctx context.Context) ([]*domain.User, error) {
	// Get online user IDs from cache
	onlineUserIDs, err := s.authService.GetOnlineUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get online users: %w", err)
	}

	// Get user details for online users
	users, err := s.GetUsersByIDs(ctx, onlineUserIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get online user details: %w", err)
	}

	return users, nil
}

// IsUserOnline checks if a specific user is currently online
func (s *UserService) IsUserOnline(ctx context.Context, userID string) (bool, error) {
	return s.authService.IsUserOnline(ctx, userID)
}

// GetUserStats returns statistics about a user
func (s *UserService) GetUserStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	user, err := s.GetProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"user_id":      user.ID,
		"username":     user.Username,
		"created_at":   user.CreatedAt,
		"last_seen":    user.LastSeen,
		"is_online":    user.IsOnline,
		"member_since": time.Since(user.CreatedAt).Hours() / 24, // days
	}

	// Add online status from cache
	isOnline, err := s.IsUserOnline(ctx, userID)
	if err == nil {
		stats["is_online"] = isOnline
	}

	return stats, nil
}

// UpdateLastSeen updates the user's last seen timestamp
func (s *UserService) UpdateLastSeen(ctx context.Context, userID string) error {
	// Update in database
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	user.LastSeen = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update last seen: %w", err)
	}

	// Update in cache
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	if err := s.cacheService.HSet(userSessionKey, "last_seen", user.LastSeen.Unix()); err != nil {
		fmt.Printf("Warning: failed to update last seen in cache: %v\n", err)
	}

	// Also update the main cache data
	s.updateUserCache(userID, user)

	return nil
}

// Helper method to update user cache
func (s *UserService) updateUserCache(userID string, user *domain.User) {
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	sessionData := map[string]interface{}{
		"user_id":   user.ID,
		"email":     user.Email,
		"username":  user.Username,
		"is_online": user.IsOnline,
		"last_seen": user.LastSeen.Unix(),
	}
	
	if err := s.cacheService.HSet(userSessionKey, "data", sessionData); err != nil {
		fmt.Printf("Warning: failed to update user cache: %v\n", err)
	}
}

// Helper method to cache user profile data
func (s *UserService) cacheUserProfile(userID string, user *domain.User, expiration time.Duration) {
	userCacheKey := fmt.Sprintf("user_profile:%s", userID)
	profileData := map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"is_online":  user.IsOnline,
		"created_at": user.CreatedAt.Unix(),
		"last_seen":  user.LastSeen.Unix(),
	}
	
	if err := s.cacheService.Set(userCacheKey, profileData, expiration); err != nil {
		fmt.Printf("Warning: failed to cache user profile: %v\n", err)
	}
	
	// Also update session cache
	s.updateUserCache(userID, user)
}

// GetUserByEmail retrieves a user by email (for internal use)
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// DeleteUser soft deletes a user (for admin use)
func (s *UserService) DeleteUser(ctx context.Context, userID string) error {
	// In a production system, you might want to soft delete or anonymize the user
	// For now, we'll just set them offline and remove from cache
	
	// Set user offline
	if err := s.SetOnlineStatus(ctx, userID, false); err != nil {
		fmt.Printf("Warning: failed to set user offline during deletion: %v\n", err)
	}

	// Remove from cache
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	if err := s.cacheService.HDel(userSessionKey, "data"); err != nil {
		fmt.Printf("Warning: failed to remove user from cache: %v\n", err)
	}

	// Remove from online users set
	if err := s.cacheService.SRem("online_users", userID); err != nil {
		fmt.Printf("Warning: failed to remove user from online set: %v\n", err)
	}

	// In a real implementation, you might want to:
	// 1. Soft delete the user in the database
	// 2. Remove them from all rooms
	// 3. Anonymize their messages
	// 4. Revoke all their tokens

	return nil
}