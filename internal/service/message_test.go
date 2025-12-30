package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	cacheMemory "chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/pkg/jwt"
)

func TestMessageService(t *testing.T) {
	// Setup
	userRepo := repoMemory.NewUserRepository()
	roomRepo := repoMemory.NewRoomRepository()
	messageRepo := repoMemory.NewMessageRepository()
	cacheService := cacheMemory.NewCacheService()
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	authService := NewAuthService(userRepo, cacheService, tokenService)
	sessionService := NewSessionService(cacheService)
	realtimeService := NewRealtimeService(cacheService)
	roomService := NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)
	messageService := NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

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

	// Create test room
	roomData := domain.CreateRoomData{
		Name:        "Test Room",
		Description: "A test room",
	}
	room, err := roomService.CreateRoom(ctx, user1.ID, roomData)
	if err != nil {
		t.Fatalf("Failed to create room: %v", err)
	}

	// Add user2 to room
	err = roomService.JoinRoom(ctx, room.ID, user2.ID)
	if err != nil {
		t.Fatalf("Failed to add user2 to room: %v", err)
	}

	t.Run("SendMessage", func(t *testing.T) {
		messageData := domain.SendMessageData{
			Content: "Hello, world!",
			RoomID:  room.ID,
		}

		message, err := messageService.SendMessage(ctx, user1.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send message: %v", err)
		}

		if message.Content != messageData.Content {
			t.Errorf("Expected message content %s, got %s", messageData.Content, message.Content)
		}
		if message.SenderID != user1.ID {
			t.Errorf("Expected sender ID %s, got %s", user1.ID, message.SenderID)
		}
		if message.RoomID != room.ID {
			t.Errorf("Expected room ID %s, got %s", room.ID, message.RoomID)
		}
		if message.Type != "text" {
			t.Errorf("Expected message type 'text', got %s", message.Type)
		}
	})

	t.Run("SendSystemMessage", func(t *testing.T) {
		content := "User joined the room"
		message, err := messageService.SendSystemMessage(ctx, room.ID, content)
		if err != nil {
			t.Fatalf("Failed to send system message: %v", err)
		}

		if message.Content != content {
			t.Errorf("Expected message content %s, got %s", content, message.Content)
		}
		if message.SenderID != "" {
			t.Errorf("Expected empty sender ID for system message, got %s", message.SenderID)
		}
		if message.Type != "system" {
			t.Errorf("Expected message type 'system', got %s", message.Type)
		}
	})

	// Send a few more messages for testing
	for i := 0; i < 3; i++ {
		messageData := domain.SendMessageData{
			Content: fmt.Sprintf("Test message %d", i+1),
			RoomID:  room.ID,
		}
		_, err := messageService.SendMessage(ctx, user2.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send test message %d: %v", i+1, err)
		}
	}

	t.Run("GetRoomMessages", func(t *testing.T) {
		messages, err := messageService.GetRoomMessages(ctx, room.ID, 10, 0)
		if err != nil {
			t.Fatalf("Failed to get room messages: %v", err)
		}

		if len(messages) < 4 { // At least 1 initial + 1 system + 3 test messages
			t.Errorf("Expected at least 4 messages, got %d", len(messages))
		}

		// Check chronological order (oldest first)
		for i := 1; i < len(messages); i++ {
			if messages[i].Timestamp.Before(messages[i-1].Timestamp) {
				t.Error("Messages should be in chronological order")
			}
		}
	})

	t.Run("GetRecentRoomMessages", func(t *testing.T) {
		messages, err := messageService.GetRecentRoomMessages(ctx, room.ID, 3)
		if err != nil {
			t.Fatalf("Failed to get recent room messages: %v", err)
		}

		if len(messages) != 3 {
			t.Errorf("Expected 3 recent messages, got %d", len(messages))
		}

		// Check chronological order (oldest first)
		for i := 1; i < len(messages); i++ {
			if messages[i].Timestamp.Before(messages[i-1].Timestamp) {
				t.Error("Messages should be in chronological order")
			}
		}
	})

	t.Run("GetMessage", func(t *testing.T) {
		// Send a message to get its ID
		messageData := domain.SendMessageData{
			Content: "Test get message",
			RoomID:  room.ID,
		}
		sentMessage, err := messageService.SendMessage(ctx, user1.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send message: %v", err)
		}

		// Get the message by ID
		retrievedMessage, err := messageService.GetMessage(ctx, sentMessage.ID)
		if err != nil {
			t.Fatalf("Failed to get message: %v", err)
		}

		if retrievedMessage.ID != sentMessage.ID {
			t.Errorf("Expected message ID %s, got %s", sentMessage.ID, retrievedMessage.ID)
		}
		if retrievedMessage.Content != sentMessage.Content {
			t.Errorf("Expected message content %s, got %s", sentMessage.Content, retrievedMessage.Content)
		}
	})

	t.Run("UpdateMessage", func(t *testing.T) {
		// Send a message to update
		messageData := domain.SendMessageData{
			Content: "Original content",
			RoomID:  room.ID,
		}
		message, err := messageService.SendMessage(ctx, user1.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send message: %v", err)
		}

		// Update the message
		newContent := "Updated content"
		updatedMessage, err := messageService.UpdateMessage(ctx, message.ID, user1.ID, newContent)
		if err != nil {
			t.Fatalf("Failed to update message: %v", err)
		}

		if updatedMessage.Content != newContent {
			t.Errorf("Expected updated content %s, got %s", newContent, updatedMessage.Content)
		}
	})

	t.Run("CanUserSendMessage", func(t *testing.T) {
		// Test participant can send message
		canSend, err := messageService.CanUserSendMessage(ctx, user1.ID, room.ID)
		if err != nil {
			t.Fatalf("Failed to check if user can send message: %v", err)
		}
		if !canSend {
			t.Error("User1 should be able to send messages")
		}

		// Test muted room
		err = roomService.MuteRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to mute room: %v", err)
		}

		// Moderator should still be able to send
		canSend, err = messageService.CanUserSendMessage(ctx, user1.ID, room.ID)
		if err != nil {
			t.Fatalf("Failed to check if moderator can send message: %v", err)
		}
		if !canSend {
			t.Error("Moderator should be able to send messages in muted room")
		}

		// Regular member should not be able to send
		canSend, err = messageService.CanUserSendMessage(ctx, user2.ID, room.ID)
		if err != nil {
			t.Fatalf("Failed to check if member can send message: %v", err)
		}
		if canSend {
			t.Error("Regular member should not be able to send messages in muted room")
		}

		// Unmute room
		err = roomService.UnmuteRoom(ctx, room.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to unmute room: %v", err)
		}
	})

	t.Run("GetMessageStats", func(t *testing.T) {
		stats, err := messageService.GetMessageStats(ctx, room.ID)
		if err != nil {
			t.Fatalf("Failed to get message stats: %v", err)
		}

		if stats["room_id"] != room.ID {
			t.Errorf("Expected room_id %s, got %v", room.ID, stats["room_id"])
		}

		totalMessages, ok := stats["total_messages"].(int)
		if !ok || totalMessages <= 0 {
			t.Errorf("Expected positive total_messages, got %v", stats["total_messages"])
		}

		if _, exists := stats["first_message"]; !exists {
			t.Error("Stats should include first_message timestamp")
		}

		if _, exists := stats["last_message"]; !exists {
			t.Error("Stats should include last_message timestamp")
		}
	})

	t.Run("SearchMessages", func(t *testing.T) {
		// Send a message with specific content to search for
		messageData := domain.SendMessageData{
			Content: "This is a unique search term",
			RoomID:  room.ID,
		}
		_, err := messageService.SendMessage(ctx, user1.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send searchable message: %v", err)
		}

		// Search for the message
		results, err := messageService.SearchMessages(ctx, room.ID, "unique", 10)
		if err != nil {
			t.Fatalf("Failed to search messages: %v", err)
		}

		found := false
		for _, message := range results {
			if message.Content == messageData.Content {
				found = true
				break
			}
		}

		if !found {
			t.Error("Search should find the message with unique term")
		}
	})

	t.Run("BroadcastTypingIndicator", func(t *testing.T) {
		err := messageService.BroadcastTypingIndicator(ctx, user1.ID, room.ID, true)
		if err != nil {
			t.Fatalf("Failed to broadcast typing indicator: %v", err)
		}

		// Stop typing
		err = messageService.BroadcastTypingIndicator(ctx, user1.ID, room.ID, false)
		if err != nil {
			t.Fatalf("Failed to broadcast stop typing indicator: %v", err)
		}
	})

	t.Run("DeleteMessage", func(t *testing.T) {
		// Send a message to delete
		messageData := domain.SendMessageData{
			Content: "Message to delete",
			RoomID:  room.ID,
		}
		message, err := messageService.SendMessage(ctx, user1.ID, messageData)
		if err != nil {
			t.Fatalf("Failed to send message: %v", err)
		}

		// Delete the message
		err = messageService.DeleteMessage(ctx, message.ID, user1.ID)
		if err != nil {
			t.Fatalf("Failed to delete message: %v", err)
		}

		// Verify message is deleted
		_, err = messageService.GetMessage(ctx, message.ID)
		if err == nil {
			t.Error("Message should be deleted")
		}
	})
}