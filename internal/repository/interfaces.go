package repository

import (
	"context"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
)

// Repository interfaces for data access
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	SetOnlineStatus(ctx context.Context, userID string, isOnline bool) error
}

type RoomRepository interface {
	Create(ctx context.Context, room *domain.Room) error
	GetByID(ctx context.Context, id string) (*domain.Room, error)
	GetByUserID(ctx context.Context, userID string) ([]*domain.Room, error)
	Update(ctx context.Context, room *domain.Room) error
	Delete(ctx context.Context, id string) error
	AddParticipant(ctx context.Context, roomID, userID string, role string) error
	RemoveParticipant(ctx context.Context, roomID, userID string) error
}

type MessageRepository interface {
	Create(ctx context.Context, message *domain.Message) error
	GetByID(ctx context.Context, id string) (*domain.Message, error)
	GetByRoomID(ctx context.Context, roomID string, limit, offset int) ([]*domain.Message, error)
	GetByRoomIDWithCursor(ctx context.Context, roomID string, limit int, cursor *time.Time) ([]*domain.Message, *time.Time, error)
	GetRecentByRoomID(ctx context.Context, roomID string, limit int) ([]*domain.Message, error)
	Update(ctx context.Context, message *domain.Message) error
	Delete(ctx context.Context, id string) error
}

type ISigningKeyRepository interface {
	Find() ([]domain.SigningKey, error)
	LoadActiveKeyByAlgorithm() ([]domain.SigningKey, error)
	DeactivateKeyByKID(kid string) error
	CleanupOldInactiveKeys(olderThan time.Duration) error
}

// Cache interface - use the cache package interface
type CacheService = cache.CacheService
