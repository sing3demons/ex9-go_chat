package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
)

type RoomService struct {
	roomRepo        repository.RoomRepository
	userRepo        repository.UserRepository
	cacheService    cache.CacheService
	sessionService  *SessionService
	realtimeService *RealtimeService
}

func NewRoomService(
	roomRepo repository.RoomRepository,
	userRepo repository.UserRepository,
	cacheService cache.CacheService,
	sessionService *SessionService,
	realtimeService *RealtimeService,
) *RoomService {
	return &RoomService{
		roomRepo:        roomRepo,
		userRepo:        userRepo,
		cacheService:    cacheService,
		sessionService:  sessionService,
		realtimeService: realtimeService,
	}
}

// CreateRoom creates a new chat room
func (s *RoomService) CreateRoom(ctx context.Context, creatorID string, data domain.CreateRoomData) (*domain.Room, error) {
	// Verify creator exists
	_, err := s.userRepo.GetByID(ctx, creatorID)
	if err != nil {
		return nil, fmt.Errorf("creator not found: %w", err)
	}

	// Create room
	room := domain.NewRoom(data, creatorID)

	// Save to database
	if err := s.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}

	// Cache room participants
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", room.ID)
	if err := s.cacheService.SAdd(roomParticipantsKey, creatorID); err != nil {
		fmt.Printf("Warning: failed to cache room participants: %v\n", err)
	}

	// Cache room metadata
	roomCacheKey := fmt.Sprintf("room_metadata:%s", room.ID)
	if err := s.cacheService.Set(roomCacheKey, room, 10*time.Minute); err != nil {
		fmt.Printf("Warning: failed to cache room metadata: %v\n", err)
	}

	// Invalidate user rooms cache
	userRoomsCacheKey := fmt.Sprintf("user_rooms:%s", creatorID)
	if err := s.cacheService.Delete(userRoomsCacheKey); err != nil {
		fmt.Printf("Warning: failed to invalidate user rooms cache: %v\n", err)
	}

	return room, nil
}

// GetRoom retrieves a room by ID
func (s *RoomService) GetRoom(ctx context.Context, roomID string) (*domain.Room, error) {
	// Try to get from cache first
	roomCacheKey := fmt.Sprintf("room_metadata:%s", roomID)
	if cachedData, err := s.cacheService.Get(roomCacheKey); err == nil {
		if roomData, ok := cachedData.(*domain.Room); ok {
			return roomData, nil
		}
	}

	// Get from database if not in cache
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room: %w", err)
	}

	// Cache room metadata for 10 minutes
	if err := s.cacheService.Set(roomCacheKey, room, 10*time.Minute); err != nil {
		fmt.Printf("Warning: failed to cache room metadata: %v\n", err)
	}

	return room, nil
}

// GetUserRooms retrieves all rooms a user is participating in
func (s *RoomService) GetUserRooms(ctx context.Context, userID string) ([]*domain.Room, error) {
	// Try to get from cache first
	userRoomsCacheKey := fmt.Sprintf("user_rooms:%s", userID)
	if cachedData, err := s.cacheService.Get(userRoomsCacheKey); err == nil {
		if roomsData, ok := cachedData.([]*domain.Room); ok {
			return roomsData, nil
		}
	}

	// Get from database if not in cache
	rooms, err := s.roomRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user rooms: %w", err)
	}

	// Cache user rooms for 5 minutes
	if err := s.cacheService.Set(userRoomsCacheKey, rooms, 5*time.Minute); err != nil {
		fmt.Printf("Warning: failed to cache user rooms: %v\n", err)
	}

	return rooms, nil
}

// JoinRoom adds a user to a room
func (s *RoomService) JoinRoom(ctx context.Context, roomID, userID string) error {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if user is already a participant
	if room.IsParticipant(userID) {
		return fmt.Errorf("user is already a participant in this room")
	}

	// Add participant to room
	if err := s.roomRepo.AddParticipant(ctx, roomID, userID, "member"); err != nil {
		return fmt.Errorf("failed to add participant: %w", err)
	}

	// Update cache
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	if err := s.cacheService.SAdd(roomParticipantsKey, userID); err != nil {
		fmt.Printf("Warning: failed to update room participants cache: %v\n", err)
	}

	// Invalidate room metadata cache
	roomCacheKey := fmt.Sprintf("room_metadata:%s", roomID)
	if err := s.cacheService.Delete(roomCacheKey); err != nil {
		fmt.Printf("Warning: failed to invalidate room metadata cache: %v\n", err)
	}

	// Invalidate user rooms cache
	userRoomsCacheKey := fmt.Sprintf("user_rooms:%s", userID)
	if err := s.cacheService.Delete(userRoomsCacheKey); err != nil {
		fmt.Printf("Warning: failed to invalidate user rooms cache: %v\n", err)
	}

	// Broadcast user joined event
	if err := s.realtimeService.BroadcastUserJoined(ctx, roomID, userID); err != nil {
		fmt.Printf("Warning: failed to broadcast user joined: %v\n", err)
	}

	return nil
}

// LeaveRoom removes a user from a room
func (s *RoomService) LeaveRoom(ctx context.Context, roomID, userID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		return fmt.Errorf("user is not a participant in this room")
	}

	// Don't allow room creator to leave (they can delete the room instead)
	if room.IsCreator(userID) {
		return fmt.Errorf("room creator cannot leave the room, delete it instead")
	}

	// Remove participant from room
	if err := s.roomRepo.RemoveParticipant(ctx, roomID, userID); err != nil {
		return fmt.Errorf("failed to remove participant: %w", err)
	}

	// Update cache
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	if err := s.cacheService.SRem(roomParticipantsKey, userID); err != nil {
		fmt.Printf("Warning: failed to update room participants cache: %v\n", err)
	}

	// Broadcast user left event
	if err := s.realtimeService.BroadcastUserLeft(ctx, roomID, userID); err != nil {
		fmt.Printf("Warning: failed to broadcast user left: %v\n", err)
	}

	return nil
}

// KickUser removes a user from a room (moderator action)
func (s *RoomService) KickUser(ctx context.Context, roomID, moderatorID, userID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if moderator has permission
	if !room.CanModerate(moderatorID) {
		return fmt.Errorf("user does not have moderation permissions")
	}

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		return fmt.Errorf("user is not a participant in this room")
	}

	// Don't allow kicking the room creator
	if room.IsCreator(userID) {
		return fmt.Errorf("cannot kick the room creator")
	}

	// Don't allow kicking other moderators (unless you're the creator)
	if room.IsModerator(userID) && !room.IsCreator(moderatorID) {
		return fmt.Errorf("cannot kick another moderator")
	}

	// Remove participant from room
	if err := s.roomRepo.RemoveParticipant(ctx, roomID, userID); err != nil {
		return fmt.Errorf("failed to kick user: %w", err)
	}

	// Update cache
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	if err := s.cacheService.SRem(roomParticipantsKey, userID); err != nil {
		fmt.Printf("Warning: failed to update room participants cache: %v\n", err)
	}

	// Broadcast user kicked event
	if err := s.realtimeService.BroadcastUserKicked(ctx, roomID, userID, moderatorID); err != nil {
		fmt.Printf("Warning: failed to broadcast user kicked: %v\n", err)
	}

	return nil
}

// MuteRoom mutes a room (prevents non-moderators from sending messages)
func (s *RoomService) MuteRoom(ctx context.Context, roomID, moderatorID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if moderator has permission
	if !room.CanModerate(moderatorID) {
		return fmt.Errorf("user does not have moderation permissions")
	}

	// Check if room is already muted
	if room.IsMuted {
		return fmt.Errorf("room is already muted")
	}

	// Mute room
	room.IsMuted = true
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return fmt.Errorf("failed to mute room: %w", err)
	}

	// Broadcast room muted event
	if err := s.realtimeService.BroadcastRoomMuted(ctx, roomID, true, moderatorID); err != nil {
		fmt.Printf("Warning: failed to broadcast room muted: %v\n", err)
	}

	return nil
}

// UnmuteRoom unmutes a room (allows all participants to send messages)
func (s *RoomService) UnmuteRoom(ctx context.Context, roomID, moderatorID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if moderator has permission
	if !room.CanModerate(moderatorID) {
		return fmt.Errorf("user does not have moderation permissions")
	}

	// Check if room is already unmuted
	if !room.IsMuted {
		return fmt.Errorf("room is not muted")
	}

	// Unmute room
	room.IsMuted = false
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return fmt.Errorf("failed to unmute room: %w", err)
	}

	// Broadcast room unmuted event
	if err := s.realtimeService.BroadcastRoomMuted(ctx, roomID, false, moderatorID); err != nil {
		fmt.Printf("Warning: failed to broadcast room unmuted: %v\n", err)
	}

	return nil
}

// PromoteToModerator promotes a user to moderator role
func (s *RoomService) PromoteToModerator(ctx context.Context, roomID, creatorID, userID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Only room creator can promote moderators
	if !room.IsCreator(creatorID) {
		return fmt.Errorf("only room creator can promote moderators")
	}

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		return fmt.Errorf("user is not a participant in this room")
	}

	// Check if user is already a moderator
	if room.IsModerator(userID) {
		return fmt.Errorf("user is already a moderator")
	}

	// Update participant role
	for i, participant := range room.Participants {
		if participant.UserID == userID {
			room.Participants[i].Role = "moderator"
			break
		}
	}

	// Save changes
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return fmt.Errorf("failed to promote user to moderator: %w", err)
	}

	return nil
}

// DemoteFromModerator demotes a moderator to regular member
func (s *RoomService) DemoteFromModerator(ctx context.Context, roomID, creatorID, userID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Only room creator can demote moderators
	if !room.IsCreator(creatorID) {
		return fmt.Errorf("only room creator can demote moderators")
	}

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		return fmt.Errorf("user is not a participant in this room")
	}

	// Check if user is a moderator
	if !room.IsModerator(userID) {
		return fmt.Errorf("user is not a moderator")
	}

	// Update participant role
	for i, participant := range room.Participants {
		if participant.UserID == userID {
			room.Participants[i].Role = "member"
			break
		}
	}

	// Save changes
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return fmt.Errorf("failed to demote user from moderator: %w", err)
	}

	return nil
}

// UpdateRoom updates room information
func (s *RoomService) UpdateRoom(ctx context.Context, roomID, userID string, updates map[string]interface{}) (*domain.Room, error) {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Check if user has permission to update room
	if !room.CanModerate(userID) {
		return nil, fmt.Errorf("user does not have permission to update room")
	}

	// Apply updates
	if name, ok := updates["name"].(string); ok && name != "" {
		room.Name = name
	}
	if description, ok := updates["description"].(string); ok {
		room.Description = description
	}

	// Save changes
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to update room: %w", err)
	}

	return room, nil
}

// DeleteRoom deletes a room (only creator can delete)
func (s *RoomService) DeleteRoom(ctx context.Context, roomID, creatorID string) error {
	// Verify room exists
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Only room creator can delete
	if !room.IsCreator(creatorID) {
		return fmt.Errorf("only room creator can delete the room")
	}

	// Delete room from database
	if err := s.roomRepo.Delete(ctx, roomID); err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}

	// Clean up cache
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	if err := s.cacheService.Delete(roomParticipantsKey); err != nil {
		fmt.Printf("Warning: failed to clean up room participants cache: %v\n", err)
	}

	return nil
}

// GetRoomParticipants returns a list of participants in a room
func (s *RoomService) GetRoomParticipants(ctx context.Context, roomID string) ([]domain.RoomParticipant, error) {
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	return room.Participants, nil
}

// IsUserInRoom checks if a user is a participant in a room
func (s *RoomService) IsUserInRoom(ctx context.Context, roomID, userID string) (bool, error) {
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return false, fmt.Errorf("room not found: %w", err)
	}

	return room.IsParticipant(userID), nil
}

// CanUserModerate checks if a user can moderate a room
func (s *RoomService) CanUserModerate(ctx context.Context, roomID, userID string) (bool, error) {
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return false, fmt.Errorf("room not found: %w", err)
	}

	return room.CanModerate(userID), nil
}

// GetRoomStats returns statistics about a room
func (s *RoomService) GetRoomStats(ctx context.Context, roomID string) (map[string]interface{}, error) {
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Count participants by role
	memberCount := 0
	moderatorCount := 0
	for _, participant := range room.Participants {
		if participant.Role == "moderator" {
			moderatorCount++
		} else {
			memberCount++
		}
	}

	stats := map[string]interface{}{
		"room_id":            room.ID,
		"name":               room.Name,
		"created_at":         room.CreatedAt,
		"is_muted":           room.IsMuted,
		"total_participants": len(room.Participants),
		"member_count":       memberCount,
		"moderator_count":    moderatorCount,
		"created_by":         room.CreatedBy,
	}

	return stats, nil
}
