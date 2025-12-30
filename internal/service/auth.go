package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
	"chat-backend/pkg/jwt"
	"chat-backend/pkg/password"
)

type AuthService struct {
	userRepo     repository.UserRepository
	cacheService cache.CacheService
	tokenService *jwt.TokenService
}

func NewAuthService(
	userRepo repository.UserRepository,
	cacheService cache.CacheService,
	tokenService *jwt.TokenService,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		cacheService: cacheService,
		tokenService: tokenService,
	}
}

func (s *AuthService) Register(ctx context.Context, userData domain.RegisterData) (*domain.User, error) {
	// Check if user already exists
	if _, err := s.userRepo.GetByEmail(ctx, userData.Email); err == nil {
		return nil, fmt.Errorf("user with email already exists")
	}

	// Hash password
	hashedPassword, err := password.Hash(userData.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := domain.NewUser(userData, hashedPassword)

	// Save to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, credentials domain.LoginData) (*domain.AuthResult, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, credentials.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if !password.Verify(credentials.Password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update user online status
	user.SetOnline()
	if err := s.userRepo.Update(ctx, user); err != nil {
		// Log error but don't fail login
		fmt.Printf("Warning: failed to update user online status: %v\n", err)
	}

	// Generate token pair
	authResult, err := s.tokenService.GenerateTokenPair(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token in cache (for revocation)
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", user.ID)
	if err := s.cacheService.Set(refreshTokenKey, authResult.RefreshToken, 24*time.Hour); err != nil {
		// Log error but don't fail login
		fmt.Printf("Warning: failed to cache refresh token: %v\n", err)
	}

	// Cache user session data for quick access
	userSessionKey := fmt.Sprintf("user_session:%s", user.ID)
	sessionData := map[string]interface{}{
		"user_id":    user.ID,
		"email":      user.Email,
		"username":   user.Username,
		"is_online":  true,
		"last_login": time.Now().Unix(),
	}
	if err := s.cacheService.HSet(userSessionKey, "data", sessionData); err != nil {
		fmt.Printf("Warning: failed to cache user session: %v\n", err)
	}

	// Add user to online users set for presence tracking
	if err := s.cacheService.SAdd("online_users", user.ID); err != nil {
		fmt.Printf("Warning: failed to add user to online set: %v\n", err)
	}

	// Remove password hash from response
	authResult.User.PasswordHash = ""

	return authResult, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (*domain.User, error) {
	// Validate token
	claims, err := s.tokenService.ValidateAccessToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Check if token is blacklisted
	isBlacklisted, err := s.IsTokenBlacklisted(ctx, claims.UserID, claims.IssuedAt.Unix())
	if err != nil {
		fmt.Printf("Warning: failed to check token blacklist: %v\n", err)
	} else if isBlacklisted {
		return nil, fmt.Errorf("token has been revoked")
	}

	// Try to get user from cache first for better performance
	userSessionKey := fmt.Sprintf("user_session:%s", claims.UserID)
	cachedData, err := s.cacheService.HGet(userSessionKey, "data")
	if err == nil {
		// User found in cache, verify it's still valid
		if sessionData, ok := cachedData.(map[string]interface{}); ok {
			if userID, exists := sessionData["user_id"].(string); exists && userID == claims.UserID {
				// Create user from cached data
				user := &domain.User{
					ID:       userID,
					Email:    sessionData["email"].(string),
					Username: sessionData["username"].(string),
					IsOnline: sessionData["is_online"].(bool),
				}
				return user, nil
			}
		}
	}

	// Cache miss or invalid data, get user from database
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Update cache with fresh user data
	sessionData := map[string]interface{}{
		"user_id":   user.ID,
		"email":     user.Email,
		"username":  user.Username,
		"is_online": user.IsOnline,
	}
	if err := s.cacheService.HSet(userSessionKey, "data", sessionData); err != nil {
		fmt.Printf("Warning: failed to update user cache: %v\n", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenString string) (*domain.AuthResult, error) {
	// Validate refresh token
	claims, err := s.tokenService.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if refresh token is still valid in cache
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", claims.Subject)
	cachedToken, err := s.cacheService.Get(refreshTokenKey)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found or expired")
	}

	if cachedToken != refreshTokenString {
		return nil, fmt.Errorf("refresh token mismatch")
	}

	// Check if user tokens are blacklisted
	isBlacklisted, err := s.IsTokenBlacklisted(ctx, claims.Subject, claims.IssuedAt.Unix())
	if err != nil {
		fmt.Printf("Warning: failed to check token blacklist: %v\n", err)
	} else if isBlacklisted {
		return nil, fmt.Errorf("refresh token has been revoked")
	}

	// Get user from database
	user, err := s.userRepo.GetByID(ctx, claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Generate new token pair
	authResult, err := s.tokenService.RefreshTokenPair(refreshTokenString, user)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh tokens: %w", err)
	}

	// Update refresh token in cache
	if err := s.cacheService.Set(refreshTokenKey, authResult.RefreshToken, 24*time.Hour); err != nil {
		fmt.Printf("Warning: failed to update cached refresh token: %v\n", err)
	}

	// Update user session cache
	userSessionKey := fmt.Sprintf("user_session:%s", user.ID)
	sessionData := map[string]interface{}{
		"user_id":     user.ID,
		"email":       user.Email,
		"username":    user.Username,
		"is_online":   user.IsOnline,
		"last_refresh": time.Now().Unix(),
	}
	if err := s.cacheService.HSet(userSessionKey, "data", sessionData); err != nil {
		fmt.Printf("Warning: failed to update user session cache: %v\n", err)
	}

	// Remove password hash from response
	authResult.User.PasswordHash = ""

	return authResult, nil
}

func (s *AuthService) Logout(ctx context.Context, userID string) error {
	// Update user offline status
	if err := s.userRepo.SetOnlineStatus(ctx, userID, false); err != nil {
		fmt.Printf("Warning: failed to update user offline status: %v\n", err)
	}

	// Remove refresh token from cache
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", userID)
	if err := s.cacheService.Delete(refreshTokenKey); err != nil {
		fmt.Printf("Warning: failed to remove refresh token from cache: %v\n", err)
	}

	// Remove user session from cache (using HDel since it was stored with HSet)
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	if err := s.cacheService.HDel(userSessionKey, "data"); err != nil {
		fmt.Printf("Warning: failed to remove user session from cache: %v\n", err)
	}

	// Remove user from online users set
	if err := s.cacheService.SRem("online_users", userID); err != nil {
		fmt.Printf("Warning: failed to remove user from online set: %v\n", err)
	}

	// Remove user's socket ID if exists
	userSocketKey := fmt.Sprintf("user_socket:%s", userID)
	if err := s.cacheService.Delete(userSocketKey); err != nil {
		fmt.Printf("Warning: failed to remove user socket from cache: %v\n", err)
	}

	return nil
}

func (s *AuthService) RevokeAllTokens(userID string) error {
	// Remove all refresh tokens for user
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", userID)
	if err := s.cacheService.Delete(refreshTokenKey); err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}

	// Remove user session from cache (using HDel since it was stored with HSet)
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	if err := s.cacheService.HDel(userSessionKey, "data"); err != nil {
		fmt.Printf("Warning: failed to remove user session from cache: %v\n", err)
	}

	// Add revoked access tokens to blacklist (using current timestamp as expiry)
	blacklistKey := fmt.Sprintf("token_blacklist:%s", userID)
	blacklistData := map[string]interface{}{
		"revoked_at": time.Now().Unix(),
		"reason":     "all_tokens_revoked",
	}
	// Set expiration to match access token expiry (15 minutes default)
	if err := s.cacheService.Set(blacklistKey, blacklistData, 15*time.Minute); err != nil {
		fmt.Printf("Warning: failed to add tokens to blacklist: %v\n", err)
	}

	// In a production system, you might also want to:
	// 1. Force key rotation to invalidate all existing tokens
	// 2. Update user's token version in database

	return nil
}

func (s *AuthService) GetUserFromToken(ctx context.Context, tokenString string) (*domain.User, error) {
	return s.ValidateToken(ctx, tokenString)
}

// IsTokenBlacklisted checks if a user's tokens have been revoked
func (s *AuthService) IsTokenBlacklisted(ctx context.Context, userID string, tokenIssuedAt int64) (bool, error) {
	blacklistKey := fmt.Sprintf("token_blacklist:%s", userID)
	
	blacklistData, err := s.cacheService.Get(blacklistKey)
	if err != nil {
		// No blacklist entry means token is valid
		return false, nil
	}

	if data, ok := blacklistData.(map[string]interface{}); ok {
		if revokedAt, exists := data["revoked_at"].(int64); exists {
			// If token was issued before revocation, it's blacklisted
			return tokenIssuedAt < revokedAt, nil
		}
	}

	return false, nil
}

// GetOnlineUsers returns a list of currently online user IDs
func (s *AuthService) GetOnlineUsers(ctx context.Context) ([]string, error) {
	members, err := s.cacheService.SMembers("online_users")
	if err != nil {
		return nil, fmt.Errorf("failed to get online users: %w", err)
	}

	userIDs := make([]string, len(members))
	for i, member := range members {
		if userID, ok := member.(string); ok {
			userIDs[i] = userID
		}
	}

	return userIDs, nil
}

// IsUserOnline checks if a specific user is currently online
func (s *AuthService) IsUserOnline(ctx context.Context, userID string) (bool, error) {
	return s.cacheService.SIsMember("online_users", userID)
}

// UpdateUserPresence updates user's online status and last seen time
func (s *AuthService) UpdateUserPresence(ctx context.Context, userID string, isOnline bool) error {
	userSessionKey := fmt.Sprintf("user_session:%s", userID)
	
	// Update presence in cache
	if err := s.cacheService.HSet(userSessionKey, "is_online", isOnline); err != nil {
		return fmt.Errorf("failed to update user presence: %w", err)
	}
	
	if err := s.cacheService.HSet(userSessionKey, "last_seen", time.Now().Unix()); err != nil {
		return fmt.Errorf("failed to update last seen: %w", err)
	}

	// Update online users set
	if isOnline {
		if err := s.cacheService.SAdd("online_users", userID); err != nil {
			return fmt.Errorf("failed to add user to online set: %w", err)
		}
	} else {
		if err := s.cacheService.SRem("online_users", userID); err != nil {
			return fmt.Errorf("failed to remove user from online set: %w", err)
		}
	}

	return nil
}
