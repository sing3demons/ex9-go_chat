package memory

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"chat-backend/internal/domain"
	"chat-backend/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepository struct {
	users     map[string]*domain.User
	emails    map[string]string
	usernames map[string]string
	mu        sync.RWMutex
}

func NewUserRepository() repository.UserRepository {
	return &UserRepository{
		users:     make(map[string]*domain.User),
		emails:    make(map[string]string),
		usernames: make(map[string]string),
	}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicate email
	if _, exists := r.emails[strings.ToLower(user.Email)]; exists {
		return fmt.Errorf("user with email already exists")
	}

	// Check for duplicate username
	if _, exists := r.usernames[strings.ToLower(user.Username)]; exists {
		return fmt.Errorf("user with username already exists")
	}

	// Generate ID if not provided
	if user.ID == "" {
		user.ID = primitive.NewObjectID().Hex()
	}

	// Store user (make a copy to avoid external modifications)
	userCopy := *user
	r.users[user.ID] = &userCopy
	r.emails[strings.ToLower(user.Email)] = user.ID
	r.usernames[strings.ToLower(user.Username)] = user.ID

	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	// Return a copy to prevent external modifications
	userCopy := *user
	return &userCopy, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, exists := r.emails[strings.ToLower(email)]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	user := r.users[userID]
	userCopy := *user
	return &userCopy, nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existingUser, exists := r.users[user.ID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Check if email changed and if new email is available
	if strings.ToLower(user.Email) != strings.ToLower(existingUser.Email) {
		if _, emailExists := r.emails[strings.ToLower(user.Email)]; emailExists {
			return fmt.Errorf("user with email already exists")
		}
		// Remove old email mapping
		delete(r.emails, strings.ToLower(existingUser.Email))
		// Add new email mapping
		r.emails[strings.ToLower(user.Email)] = user.ID
	}

	// Check if username changed and if new username is available
	if strings.ToLower(user.Username) != strings.ToLower(existingUser.Username) {
		if _, usernameExists := r.usernames[strings.ToLower(user.Username)]; usernameExists {
			return fmt.Errorf("user with username already exists")
		}
		// Remove old username mapping
		delete(r.usernames, strings.ToLower(existingUser.Username))
		// Add new username mapping
		r.usernames[strings.ToLower(user.Username)] = user.ID
	}

	// Update user (make a copy to avoid external modifications)
	userCopy := *user
	r.users[user.ID] = &userCopy

	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return fmt.Errorf("user not found")
	}

	// Remove from all maps
	delete(r.users, id)
	delete(r.emails, strings.ToLower(user.Email))
	delete(r.usernames, strings.ToLower(user.Username))

	return nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, exists := r.usernames[strings.ToLower(username)]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	user := r.users[userID]
	userCopy := *user
	return &userCopy, nil
}

func (r *UserRepository) SetOnlineStatus(ctx context.Context, userID string, isOnline bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	if isOnline {
		user.SetOnline()
	} else {
		user.SetOffline()
	}

	return nil
}

// Helper methods for testing
func (r *UserRepository) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users = make(map[string]*domain.User)
	r.emails = make(map[string]string)
	r.usernames = make(map[string]string)
}

func (r *UserRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.users)
}
