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

type RoomRepository struct {
	rooms map[string]*domain.Room
	mu    sync.RWMutex
}

func NewRoomRepository() repository.RoomRepository {
	return &RoomRepository{
		rooms: make(map[string]*domain.Room),
	}
}

func (r *RoomRepository) Create(ctx context.Context, room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate ID if not provided
	if room.ID == "" {
		room.ID = uuid.New().String()
	}

	// Check if room already exists
	if _, exists := r.rooms[room.ID]; exists {
		return fmt.Errorf("room with ID %s already exists", room.ID)
	}

	// Create a copy to avoid external modifications
	roomCopy := *room
	roomCopy.Participants = make([]domain.RoomParticipant, len(room.Participants))
	copy(roomCopy.Participants, room.Participants)

	// Set room ID for all participants
	for i := range roomCopy.Participants {
		roomCopy.Participants[i].RoomID = room.ID
	}

	r.rooms[room.ID] = &roomCopy
	return nil
}

func (r *RoomRepository) GetByID(ctx context.Context, id string) (*domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	room, exists := r.rooms[id]
	if !exists {
		return nil, fmt.Errorf("room not found")
	}

	// Return a copy to avoid external modifications
	roomCopy := *room
	roomCopy.Participants = make([]domain.RoomParticipant, len(room.Participants))
	copy(roomCopy.Participants, room.Participants)

	return &roomCopy, nil
}

func (r *RoomRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var userRooms []*domain.Room

	for _, room := range r.rooms {
		// Check if user is a participant
		for _, participant := range room.Participants {
			if participant.UserID == userID {
				// Create a copy
				roomCopy := *room
				roomCopy.Participants = make([]domain.RoomParticipant, len(room.Participants))
				copy(roomCopy.Participants, room.Participants)
				userRooms = append(userRooms, &roomCopy)
				break
			}
		}
	}

	// Sort by created_at descending
	sort.Slice(userRooms, func(i, j int) bool {
		return userRooms[i].CreatedAt.After(userRooms[j].CreatedAt)
	})

	return userRooms, nil
}

func (r *RoomRepository) Update(ctx context.Context, room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.rooms[room.ID]; !exists {
		return fmt.Errorf("room not found")
	}

	// Create a copy to avoid external modifications
	roomCopy := *room
	roomCopy.Participants = make([]domain.RoomParticipant, len(room.Participants))
	copy(roomCopy.Participants, room.Participants)

	r.rooms[room.ID] = &roomCopy
	return nil
}

func (r *RoomRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.rooms[id]; !exists {
		return fmt.Errorf("room not found")
	}

	delete(r.rooms, id)
	return nil
}

func (r *RoomRepository) AddParticipant(ctx context.Context, roomID, userID string, role string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	room, exists := r.rooms[roomID]
	if !exists {
		return fmt.Errorf("room not found")
	}

	// Check if user is already a participant
	for _, participant := range room.Participants {
		if participant.UserID == userID {
			return fmt.Errorf("user already a participant")
		}
	}

	// Add participant
	participant := domain.RoomParticipant{
		UserID:   userID,
		RoomID:   roomID,
		Role:     role,
		JoinedAt: time.Now(),
	}

	room.Participants = append(room.Participants, participant)
	return nil
}

func (r *RoomRepository) RemoveParticipant(ctx context.Context, roomID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	room, exists := r.rooms[roomID]
	if !exists {
		return fmt.Errorf("room not found")
	}

	// Find and remove participant
	for i, participant := range room.Participants {
		if participant.UserID == userID {
			room.Participants = append(room.Participants[:i], room.Participants[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("user not found in room")
}