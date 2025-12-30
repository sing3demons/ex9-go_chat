package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
	"chat-backend/pkg/jwt"
	"chat-backend/pkg/password"
)

type AuthService struct {
	userRepo     repository.UserRepository
	cacheService repository.CacheService
	tokenService *jwt.TokenService
}

func NewAuthService(
	userRepo repository.UserRepository,
	cacheService repository.CacheService,
	tokenService *jwt.TokenService,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		cacheService: cacheService,
		tokenService: tokenService,
	}
}

func (s *AuthService) Register(userData domain.RegisterData) (*domain.User, error) {
	ctx := context.Background()
	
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

func (s *AuthService) Login(credentials domain.LoginData) (*domain.AuthResult, error) {
	ctx := context.Background()
	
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

	// Remove password hash from response
	authResult.User.PasswordHash = ""

	return authResult, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*domain.User, error) {
	ctx := context.Background()
	
	// Validate token
	claims, err := s.tokenService.ValidateAccessToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Get user from database
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

func (s *AuthService) RefreshToken(refreshTokenString string) (*domain.AuthResult, error) {
	ctx := context.Background()
	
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

	// Remove password hash from response
	authResult.User.PasswordHash = ""

	return authResult, nil
}

func (s *AuthService) Logout(userID string) error {
	ctx := context.Background()
	
	// Update user offline status
	if err := s.userRepo.SetOnlineStatus(ctx, userID, false); err != nil {
		fmt.Printf("Warning: failed to update user offline status: %v\n", err)
	}

	// Remove refresh token from cache
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", userID)
	if err := s.cacheService.Delete(refreshTokenKey); err != nil {
		fmt.Printf("Warning: failed to remove refresh token from cache: %v\n", err)
	}

	return nil
}

func (s *AuthService) RevokeAllTokens(userID string) error {
	// Remove all refresh tokens for user
	refreshTokenKey := fmt.Sprintf("refresh_token:%s", userID)
	if err := s.cacheService.Delete(refreshTokenKey); err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}

	// In a production system, you might also want to:
	// 1. Add revoked access tokens to a blacklist
	// 2. Force key rotation to invalidate all existing tokens
	// 3. Update user's token version in database

	return nil
}

func (s *AuthService) GetUserFromToken(tokenString string) (*domain.User, error) {
	return s.ValidateToken(tokenString)
}