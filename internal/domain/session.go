package domain

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Session struct {
	UserID       primitive.ObjectID  `bson:"user_id" json:"userId"`
	SocketID     string              `bson:"socket_id" json:"socketId"`
	RoomID       *primitive.ObjectID `bson:"room_id,omitempty" json:"roomId,omitempty"`
	LastActivity time.Time           `bson:"last_activity" json:"lastActivity"`
}

type JWTClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	KeyID    string `json:"kid"`
	jwt.RegisteredClaims
}

type AuthResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	User         *User  `json:"user"`
}

// Business logic methods
func (s *Session) UpdateActivity() {
	s.LastActivity = time.Now()
}

func (s *Session) IsActive(timeout time.Duration) bool {
	return time.Since(s.LastActivity) < timeout
}

func NewSession(userID primitive.ObjectID, socketID string) *Session {
	return &Session{
		UserID:       userID,
		SocketID:     socketID,
		LastActivity: time.Now(),
	}
}

func NewAuthResult(accessToken, refreshToken string, expiresIn int64, user *User) *AuthResult {
	return &AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		TokenType:    "Bearer",
		User:         user,
	}
}