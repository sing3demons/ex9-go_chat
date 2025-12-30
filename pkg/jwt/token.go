package jwt

import (
	"fmt"
	"time"

	"chat-backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TokenService struct {
	jwksService      *JWKSService
	accessTokenTTL   time.Duration
	refreshTokenTTL  time.Duration
}

func NewTokenService(jwksService *JWKSService, accessTTL, refreshTTL time.Duration) *TokenService {
	return &TokenService{
		jwksService:     jwksService,
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}
}

func (t *TokenService) GenerateTokenPair(user *domain.User) (*domain.AuthResult, error) {
	now := time.Now()
	
	// Get current private key
	keyID := t.jwksService.GetCurrentKeyID()
	privateKey, err := t.jwksService.GetPrivateKey(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}

	// Create access token claims
	accessClaims := &domain.JWTClaims{
		UserID:   user.ID.Hex(),
		Username: user.Username,
		KeyID:    keyID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(t.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "chat-backend",
			Subject:   user.ID.Hex(),
			ID:        primitive.NewObjectID().Hex(),
		},
	}

	// Create access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessToken.Header["kid"] = keyID

	accessTokenString, err := accessToken.SignedString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	// Create refresh token claims (longer TTL, no user info)
	refreshClaims := &jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(t.refreshTokenTTL)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		Issuer:    "chat-backend",
		Subject:   user.ID.Hex(),
		ID:        primitive.NewObjectID().Hex(),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshToken.Header["kid"] = keyID

	refreshTokenString, err := refreshToken.SignedString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return domain.NewAuthResult(
		accessTokenString,
		refreshTokenString,
		int64(t.accessTokenTTL.Seconds()),
		user,
	), nil
}

func (t *TokenService) ValidateAccessToken(tokenString string) (*domain.JWTClaims, error) {
	token, err := t.jwksService.ValidateToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*domain.JWTClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	if !token.Valid {
		return nil, fmt.Errorf("token is not valid")
	}

	return claims, nil
}

func (t *TokenService) ValidateRefreshToken(tokenString string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Check signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// Get key ID from token header
		keyID, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("missing key ID in token header")
		}

		// Get public key for validation
		return t.jwksService.GetPublicKeyForValidation(keyID)
	})

	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return nil, fmt.Errorf("invalid refresh token claims")
	}

	if !token.Valid {
		return nil, fmt.Errorf("refresh token is not valid")
	}

	return claims, nil
}

func (t *TokenService) RefreshTokenPair(refreshTokenString string, user *domain.User) (*domain.AuthResult, error) {
	// Validate refresh token
	_, err := t.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Generate new token pair
	return t.GenerateTokenPair(user)
}

func (t *TokenService) ExtractUserIDFromToken(tokenString string) (primitive.ObjectID, error) {
	claims, err := t.ValidateAccessToken(tokenString)
	if err != nil {
		return primitive.NilObjectID, err
	}

	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("invalid user ID in token: %w", err)
	}

	return userID, nil
}