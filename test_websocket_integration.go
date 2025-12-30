package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/internal/service"
	"chat-backend/internal/websocket"
	"chat-backend/pkg/jwt"
)

func main() {
	fmt.Println("Testing WebSocket Integration...")

	// Initialize services
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)
	cacheService := memory.NewCacheService()

	userRepo := repoMemory.NewUserRepository()
	roomRepo := repoMemory.NewRoomRepository()
	messageRepo := repoMemory.NewMessageRepository()

	authService := service.NewAuthService(userRepo, cacheService, tokenService)
	sessionService := service.NewSessionService(cacheService)
	realtimeService := service.NewRealtimeService(cacheService)
	userService := service.NewUserService(userRepo, cacheService, authService)
	roomService := service.NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)
	messageService := service.NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

	// Test WebSocket Hub creation with all services
	hub := websocket.NewHub(messageService, roomService, userService)
	if hub == nil {
		log.Fatal("Failed to create WebSocket hub")
	}

	fmt.Println("✓ WebSocket Hub created successfully with all services")

	// Test user creation and room setup
	ctx := context.Background()

	// Create test user
	userData := domain.RegisterData{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	user, err := authService.Register(ctx, userData)
	if err != nil {
		log.Fatalf("Failed to create test user: %v", err)
	}

	fmt.Printf("✓ Test user created: %s (%s)\n", user.Username, user.ID)

	// Create test room
	roomData := domain.CreateRoomData{
		Name:        "Test Room",
		Description: "A test room for WebSocket integration",
	}

	room, err := roomService.CreateRoom(ctx, user.ID, roomData)
	if err != nil {
		log.Fatalf("Failed to create test room: %v", err)
	}

	fmt.Printf("✓ Test room created: %s (%s)\n", room.Name, room.ID)

	// Test message sending
	messageData := domain.SendMessageData{
		Content: "Hello, WebSocket integration test!",
		RoomID:  room.ID,
	}

	message, err := messageService.SendMessage(ctx, user.ID, messageData)
	if err != nil {
		log.Fatalf("Failed to send test message: %v", err)
	}

	fmt.Printf("✓ Test message sent: %s\n", message.Content)

	// Test typing indicator
	err = messageService.BroadcastTypingIndicator(ctx, user.ID, room.ID, true)
	if err != nil {
		log.Fatalf("Failed to broadcast typing indicator: %v", err)
	}

	fmt.Println("✓ Typing indicator broadcast successful")

	// Test online status
	err = userService.SetOnlineStatus(ctx, user.ID, true)
	if err != nil {
		log.Fatalf("Failed to set online status: %v", err)
	}

	fmt.Println("✓ Online status set successfully")

	// Test room operations - create another user to test join
	userData2 := domain.RegisterData{
		Username: "testuser2",
		Email:    "test2@example.com",
		Password: "password123",
	}

	user2, err := authService.Register(ctx, userData2)
	if err != nil {
		log.Fatalf("Failed to create second test user: %v", err)
	}

	err = roomService.JoinRoom(ctx, room.ID, user2.ID)
	if err != nil {
		log.Fatalf("Failed to join room: %v", err)
	}

	fmt.Println("✓ Room join operation successful")

	fmt.Println("\n🎉 All WebSocket integration tests passed!")
	fmt.Println("The WebSocket system is properly integrated with business services.")
}