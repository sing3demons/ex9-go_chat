package service

import (
	"context"
	"testing"
	"time"

	cacheMemory "chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/pkg/jwt"
)

func TestRoomService(t *testing.T) {
	// Setup
	userRepo := repoMemory.NewUserRepository()
	roomRepo := repoMemory.NewRoomRepository()
	cacheService := cacheMemory.NewCacheService()
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	authService := NewAuthService(userRepo, cacheService, tokenService)
	sessionService := NewSessionService(cacheService)
	realtimeService := NewRealtimeService(cacheService)
	roomService := NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)

	ctx := context.Background()

	// Create test users
	user1Data := domain.RegisterData{
		Email:    "user1@example.com",
		Username: "user1",
		Password: "password123",
	}
	user1, err := authService.Register(ctx, user1Data)
	if err != nil {
		t.Fatalf("Failed to register user1: %v", err)
	}

	user2Data := domain.RegisterData{
		Email:    "user2@example.com",
		Username: "user2",
		Password: "password123",
	}
	user2, err := authService.Register(ctx, user2Data)
	if err != nil {
		t.Fatalf("Failed to register user2: %v", err)
	}

	// Create a room for tests
	roomData := domain.CreateRoomData{
		Name:        "Test Room",
		Description: "A test room",
	}
	var room *domain.Room

	t.Run("CreateRoom", func(t *testing.T) {
		createdRoom, err := roomService.CreateRoom(ctx, user1.ID, roomData)
		if err != nil {
			t.Fatalf("Failed to create room: %v", err)
		}

		room = createdRoom // Store for other tests

		if room.Name != roomData.Name {
			t.Errorf("Expected room name %s, got %s", roomData.Name, room.Name)
		}
		if room.Description != roomData.Description {
			t.Errorf("Expected room description %s, got %s", roomData.Description, room.Description)
		}
		if room.CreatedBy != user1.ID {
			t.Errorf("Expected room creator %s, got %s", user1.ID, room.CreatedBy)
		}
		if len(room.Participants) != 1 {
			t.Errorf("Expected 1 participant, got %d", len(room.Participants))
		}
		if room.Participants[0].UserID != user1.ID {
			t.Errorf("Expected creator to be participant")
		}
		if room.Participants[0].Role != "moderator" {
			t.Errorf("Expected creator to be moderator")
		}
	})

	t.Run("GetRoom", func(t *testing.T) {
		retrievedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get room: %v", err)
		}

		if retrievedRoom.ID != room.ID {
			t.Errorf("Expected room ID %s, got %s", room.ID, retrievedRoom.ID)
		}
		if retrievedRoom.Name != room.Name {
			t.Errorf("Expected room name %s, got %s", room.Name, retrievedRoom.Name)
		}
	})

	t.Run("JoinRoom", func(t *testing.T) {
		err := roomService.JoinRoom(ctx, room.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to join room: %v", err)
		}

		// Verify user is now a participant
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if len(updatedRoom.Participants) != 2 {
			t.Errorf("Expected 2 participants, got %d", len(updatedRoom.Participants))
		}

		found := false
		for _, participant := range updatedRoom.Participants {
			if participant.UserID == user2.ID {
				found = true
				if participant.Role != "member" {
					t.Errorf("Expected user2 to be member, got %s", participant.Role)
				}
				break
			}
		}
		if !found {
			t.Error("User2 should be a participant")
		}
	})

	t.Run("GetUserRooms", func(t *testing.T) {
		rooms, err := roomService.GetUserRooms(ctx, user1.ID)
		if err != nil {
			t.Fatalf("Failed to get user rooms: %v", err)
		}

		if len(rooms) != 1 {
			t.Errorf("Expected 1 room, got %d", len(rooms))
		}
		if rooms[0].ID != room.ID {
			t.Errorf("Expected room ID %s, got %s", room.ID, rooms[0].ID)
		}
	})

	t.Run("MuteRoom", func(t *testing.T) {
		err := roomService.MuteRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to mute room: %v", err)
		}

		// Verify room is muted
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if !updatedRoom.IsMuted {
			t.Error("Room should be muted")
		}
	})

	t.Run("UnmuteRoom", func(t *testing.T) {
		err := roomService.UnmuteRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to unmute room: %v", err)
		}

		// Verify room is unmuted
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if updatedRoom.IsMuted {
			t.Error("Room should be unmuted")
		}
	})

	t.Run("PromoteToModerator", func(t *testing.T) {
		err := roomService.PromoteToModerator(ctx, room.ID, user1.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to promote user to moderator: %v", err)
		}

		// Verify user2 is now a moderator
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if !updatedRoom.IsModerator(user2.ID) {
			t.Error("User2 should be a moderator")
		}
	})

	t.Run("DemoteFromModerator", func(t *testing.T) {
		err := roomService.DemoteFromModerator(ctx, room.ID, user1.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to demote user from moderator: %v", err)
		}

		// Verify user2 is no longer a moderator
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if updatedRoom.IsModerator(user2.ID) {
			t.Error("User2 should not be a moderator")
		}
	})

	t.Run("UpdateRoom", func(t *testing.T) {
		updates := map[string]interface{}{
			"name":        "Updated Room Name",
			"description": "Updated description",
		}

		updatedRoom, err := roomService.UpdateRoom(ctx, room.ID, user1.ID, updates)
		if err != nil {
			t.Fatalf("Failed to update room: %v", err)
		}

		if updatedRoom.Name != "Updated Room Name" {
			t.Errorf("Expected updated name 'Updated Room Name', got %s", updatedRoom.Name)
		}
		if updatedRoom.Description != "Updated description" {
			t.Errorf("Expected updated description 'Updated description', got %s", updatedRoom.Description)
		}
	})

	t.Run("GetRoomStats", func(t *testing.T) {
		stats, err := roomService.GetRoomStats(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get room stats: %v", err)
		}

		if stats["room_id"] != room.ID {
			t.Errorf("Expected room_id %s, got %v", room.ID, stats["room_id"])
		}
		if stats["total_participants"].(int) != 2 {
			t.Errorf("Expected 2 total participants, got %v", stats["total_participants"])
		}
		if stats["created_by"] != user1.ID {
			t.Errorf("Expected created_by %s, got %v", user1.ID, stats["created_by"])
		}
	})

	t.Run("IsUserInRoom", func(t *testing.T) {
		isInRoom, err := roomService.IsUserInRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to check if user is in room: %v", err)
		}
		if !isInRoom {
			t.Error("User1 should be in room")
		}

		isInRoom, err = roomService.IsUserInRoom(ctx, room.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to check if user is in room: %v", err)
		}
		if !isInRoom {
			t.Error("User2 should be in room")
		}
	})

	t.Run("CanUserModerate", func(t *testing.T) {
		canModerate, err := roomService.CanUserModerate(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to check if user can moderate: %v", err)
		}
		if !canModerate {
			t.Error("User1 should be able to moderate (creator)")
		}

		canModerate, err = roomService.CanUserModerate(ctx, room.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to check if user can moderate: %v", err)
		}
		if canModerate {
			t.Error("User2 should not be able to moderate (regular member)")
		}
	})

	t.Run("LeaveRoom", func(t *testing.T) {
		err := roomService.LeaveRoom(ctx, room.ID, user2.ID)
		if err != nil {
			t.Fatalf("Failed to leave room: %v", err)
		}

		// Verify user2 is no longer a participant
		updatedRoom, err := roomService.GetRoom(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get updated room: %v", err)
		}

		if len(updatedRoom.Participants) != 1 {
			t.Errorf("Expected 1 participant, got %d", len(updatedRoom.Participants))
		}
		if updatedRoom.IsParticipant(user2.ID) {
			t.Error("User2 should not be a participant")
		}
	})

	t.Run("DeleteRoom", func(t *testing.T) {
		err := roomService.DeleteRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to delete room: %v", err)
		}

		// Verify room is deleted
		_, err = roomService.GetRoom(ctx, room.ID)
		if err == nil {
			t.Error("Room should be deleted")
		}
	})
}