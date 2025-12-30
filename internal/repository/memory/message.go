package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"chat-backend/internal/domain"
	"chat-backend/internal/repository"

	"github.com/google/uuid"
)

type MessageRepository struct {
	messages map[string]*domain.Message
	mu       sync.RWMutex
}

func NewMessageRepository() repository.MessageRepository {
	return &MessageRepository{
		messages: make(map[string]*domain.Message),
	}
}

func (r *MessageRepository) Create(ctx context.Context, message *domain.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate ID if not provided
	if message.ID == "" {
		message.ID = uuid.New().String()
	}

	// Check if message already exists
	if _, exists := r.messages[message.ID]; exists {
		return fmt.Errorf("message with ID %s already exists", message.ID)
	}

	// Create a copy to avoid external modifications
	messageCopy := *message
	r.messages[message.ID] = &messageCopy

	return nil
}

func (r *MessageRepository) GetByID(ctx context.Context, id string) (*domain.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	message, exists := r.messages[id]
	if !exists {
		return nil, fmt.Errorf("message not found")
	}

	// Return a copy to avoid external modifications
	messageCopy := *message
	return &messageCopy, nil
}

func (r *MessageRepository) GetByRoomID(ctx context.Context, roomID string, limit, offset int) ([]*domain.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var roomMessages []*domain.Message

	// Collect all messages for the room
	for _, message := range r.messages {
		if message.RoomID == roomID {
			messageCopy := *message
			roomMessages = append(roomMessages, &messageCopy)
		}
	}

	// Sort by timestamp (oldest first)
	sort.Slice(roomMessages, func(i, j int) bool {
		return roomMessages[i].Timestamp.Before(roomMessages[j].Timestamp)
	})

	// Apply pagination
	start := offset
	if start > len(roomMessages) {
		return []*domain.Message{}, nil
	}

	end := start + limit
	if end > len(roomMessages) {
		end = len(roomMessages)
	}

	return roomMessages[start:end], nil
}

func (r *MessageRepository) GetRecentByRoomID(ctx context.Context, roomID string, limit int) ([]*domain.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var roomMessages []*domain.Message

	// Collect all messages for the room
	for _, message := range r.messages {
		if message.RoomID == roomID {
			messageCopy := *message
			roomMessages = append(roomMessages, &messageCopy)
		}
	}

	// Sort by timestamp descending (newest first)
	sort.Slice(roomMessages, func(i, j int) bool {
		return roomMessages[i].Timestamp.After(roomMessages[j].Timestamp)
	})

	// Take the most recent messages up to limit
	if len(roomMessages) > limit {
		roomMessages = roomMessages[:limit]
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(roomMessages)-1; i < j; i, j = i+1, j-1 {
		roomMessages[i], roomMessages[j] = roomMessages[j], roomMessages[i]
	}

	return roomMessages, nil
}

func (r *MessageRepository) Update(ctx context.Context, message *domain.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.messages[message.ID]; !exists {
		return fmt.Errorf("message not found")
	}

	// Create a copy to avoid external modifications
	messageCopy := *message
	r.messages[message.ID] = &messageCopy

	return nil
}

func (r *MessageRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.messages[id]; !exists {
		return fmt.Errorf("message not found")
	}

	delete(r.messages, id)
	return nil
}

// GetByRoomIDWithCursor retrieves messages from a room using cursor-based pagination for better performance
func (r *MessageRepository) GetByRoomIDWithCursor(ctx context.Context, roomID string, limit int, cursor *time.Time) ([]*domain.Message, *time.Time, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var roomMessages []*domain.Message

	// Collect all messages for the room
	for _, message := range r.messages {
		if message.RoomID == roomID {
			// Apply cursor filter if provided
			if cursor == nil || message.Timestamp.Before(*cursor) {
				messageCopy := *message
				roomMessages = append(roomMessages, &messageCopy)
			}
		}
	}

	// Sort by timestamp descending (newest first)
	sort.Slice(roomMessages, func(i, j int) bool {
		return roomMessages[i].Timestamp.After(roomMessages[j].Timestamp)
	})

	// Determine next cursor and trim if needed
	var nextCursor *time.Time
	if len(roomMessages) > limit {
		nextCursor = &roomMessages[limit-1].Timestamp
		roomMessages = roomMessages[:limit]
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(roomMessages)-1; i < j; i, j = i+1, j-1 {
		roomMessages[i], roomMessages[j] = roomMessages[j], roomMessages[i]
	}

	return roomMessages, nextCursor, nil
}