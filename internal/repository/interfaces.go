package repository

import (
	"time"

	"chat-backend/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Repository interfaces for data access
type UserRepository interface {
	Create(user *domain.User) error
	GetByID(id primitive.ObjectID) (*domain.User, error)
	GetByEmail(email string) (*domain.User, error)
	Update(user *domain.User) error
	SetOnlineStatus(userID primitive.ObjectID, isOnline bool) error
}

type RoomRepository interface {
	Create(room *domain.Room) error
	GetByID(id primitive.ObjectID) (*domain.Room, error)
	GetByUserID(userID primitive.ObjectID) ([]*domain.Room, error)
	Update(room *domain.Room) error
	AddParticipant(roomID, userID primitive.ObjectID, role string) error
	RemoveParticipant(roomID, userID primitive.ObjectID) error
}

type MessageRepository interface {
	Create(message *domain.Message) error
	GetByRoomID(roomID primitive.ObjectID, limit, offset int) ([]*domain.Message, error)
	GetRecentByRoomID(roomID primitive.ObjectID, limit int) ([]*domain.Message, error)
}

// Cache interface
type CacheService interface {
	Set(key string, value interface{}, expiration time.Duration) error
	Get(key string) (interface{}, error)
	Delete(key string) error
	Publish(channel string, message interface{}) error
	Subscribe(channel string) (<-chan interface{}, error)
}