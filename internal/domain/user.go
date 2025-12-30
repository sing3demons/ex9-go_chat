package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username     string             `bson:"username" json:"username" validate:"required,min=3,max=50"`
	Email        string             `bson:"email" json:"email" validate:"required,email"`
	PasswordHash string             `bson:"password_hash" json:"-"`
	CreatedAt    time.Time          `bson:"created_at" json:"createdAt"`
	LastSeen     time.Time          `bson:"last_seen" json:"lastSeen"`
	IsOnline     bool               `bson:"is_online" json:"isOnline"`
}

type RegisterData struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginData struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserUpdates struct {
	Username *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
}

// Business logic methods
func (u *User) SetOnline() {
	u.IsOnline = true
	u.LastSeen = time.Now()
}

func (u *User) SetOffline() {
	u.IsOnline = false
	u.LastSeen = time.Now()
}

func NewUser(data RegisterData, passwordHash string) *User {
	now := time.Now()
	return &User{
		Username:     data.Username,
		Email:        data.Email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		LastSeen:     now,
		IsOnline:     false,
	}
}