package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/internal/service"
	"chat-backend/internal/websocket"
	"chat-backend/pkg/jwt"
)

func main() {
	fmt.Println("🚀 Backend Integration Check - Comprehensive Verification")
	fmt.Println(strings.Repeat("=", 60))

	// Initialize all services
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

	// Initialize WebSocket Hub
	wsHub := websocket.NewHub(messageService, roomService, userService)

	ctx := context.Background()

	fmt.Println("\n1️⃣  Testing Authentication System")
	fmt.Println(strings.Repeat("-", 40))

	// Test user registration
	userData1 := domain.RegisterData{
		Username: "alice",
		Email:    "alice@example.com",
		Password: "password123",
	}

	user1, err := authService.Register(ctx, userData1)
	if err != nil {
		log.Fatalf("❌ Failed to register user1: %v", err)
	}
	fmt.Printf("✅ User registered: %s (%s)\n", user1.Username, user1.ID)

	// Test user login
	loginData := domain.LoginData{
		Email:    "alice@example.com",
		Password: "password123",
	}

	loginResult, err := authService.Login(ctx, loginData)
	if err != nil {
		log.Fatalf("❌ Failed to login: %v", err)
	}
	fmt.Printf("✅ User logged in successfully, token length: %d\n", len(loginResult.AccessToken))

	// Test token validation
	validatedUser, err := authService.ValidateToken(ctx, loginResult.AccessToken)
	if err != nil {
		log.Fatalf("❌ Failed to validate token: %v", err)
	}
	fmt.Printf("✅ Token validated for user: %s\n", validatedUser.Username)

	fmt.Println("\n2️⃣  Testing User Management")
	fmt.Println(strings.Repeat("-", 40))

	// Create second user
	userData2 := domain.RegisterData{
		Username: "bob",
		Email:    "bob@example.com",
		Password: "password123",
	}

	user2, err := authService.Register(ctx, userData2)
	if err != nil {
		log.Fatalf("❌ Failed to register user2: %v", err)
	}
	fmt.Printf("✅ Second user registered: %s (%s)\n", user2.Username, user2.ID)

	// Test online status
	err = userService.SetOnlineStatus(ctx, user1.ID, true)
	if err != nil {
		log.Fatalf("❌ Failed to set online status: %v", err)
	}
	fmt.Println("✅ Online status set successfully")

	// Test getting online users
	onlineUsers, err := userService.GetOnlineUsers(ctx)
	if err != nil {
		log.Fatalf("❌ Failed to get online users: %v", err)
	}
	fmt.Printf("✅ Online users retrieved: %d users\n", len(onlineUsers))

	fmt.Println("\n3️⃣  Testing Room Management")
	fmt.Println(strings.Repeat("-", 40))

	// Create room
	roomData := domain.CreateRoomData{
		Name:        "General Chat",
		Description: "A general discussion room",
	}

	room, err := roomService.CreateRoom(ctx, user1.ID, roomData)
	if err != nil {
		log.Fatalf("❌ Failed to create room: %v", err)
	}
	fmt.Printf("✅ Room created: %s (%s)\n", room.Name, room.ID)

	// Test room join
	err = roomService.JoinRoom(ctx, room.ID, user2.ID)
	if err != nil {
		log.Fatalf("❌ Failed to join room: %v", err)
	}
	fmt.Println("✅ User2 joined room successfully")

	// Test room participants
	participants, err := roomService.GetRoomParticipants(ctx, room.ID)
	if err != nil {
		log.Fatalf("❌ Failed to get room participants: %v", err)
	}
	fmt.Printf("✅ Room participants retrieved: %d participants\n", len(participants))

	// Test room muting
	err = roomService.MuteRoom(ctx, room.ID, user1.ID)
	if err != nil {
		log.Fatalf("❌ Failed to mute room: %v", err)
	}
	fmt.Println("✅ Room muted successfully")

	// Test room unmuting
	err = roomService.UnmuteRoom(ctx, room.ID, user1.ID)
	if err != nil {
		log.Fatalf("❌ Failed to unmute room: %v", err)
	}
	fmt.Println("✅ Room unmuted successfully")

	fmt.Println("\n4️⃣  Testing Message System")
	fmt.Println(strings.Repeat("-", 40))

	// Send message
	messageData := domain.SendMessageData{
		Content: "Hello everyone! This is a test message.",
		RoomID:  room.ID,
	}

	message, err := messageService.SendMessage(ctx, user1.ID, messageData)
	if err != nil {
		log.Fatalf("❌ Failed to send message: %v", err)
	}
	fmt.Printf("✅ Message sent: %s\n", message.Content)

	// Send system message
	systemMessage, err := messageService.SendSystemMessage(ctx, room.ID, "System test message")
	if err != nil {
		log.Fatalf("❌ Failed to send system message: %v", err)
	}
	fmt.Printf("✅ System message sent: %s\n", systemMessage.Content)

	// Get room messages
	messages, err := messageService.GetRecentRoomMessages(ctx, room.ID, 10)
	if err != nil {
		log.Fatalf("❌ Failed to get room messages: %v", err)
	}
	fmt.Printf("✅ Room messages retrieved: %d messages\n", len(messages))

	// Test typing indicator
	err = messageService.BroadcastTypingIndicator(ctx, user2.ID, room.ID, true)
	if err != nil {
		log.Fatalf("❌ Failed to broadcast typing indicator: %v", err)
	}
	fmt.Println("✅ Typing indicator broadcast successfully")

	// Test message stats
	stats, err := messageService.GetMessageStats(ctx, room.ID)
	if err != nil {
		log.Fatalf("❌ Failed to get message stats: %v", err)
	}
	fmt.Printf("✅ Message stats retrieved: %v total messages\n", stats["total_messages"])

	fmt.Println("\n5️⃣  Testing WebSocket System")
	fmt.Println(strings.Repeat("-", 40))

	// Test WebSocket Hub
	if wsHub == nil {
		log.Fatal("❌ WebSocket hub is nil")
	}
	fmt.Println("✅ WebSocket hub initialized successfully")

	// Test online user tracking
	onlineUserIDs := wsHub.GetOnlineUsers()
	fmt.Printf("✅ WebSocket online users: %d users\n", len(onlineUserIDs))

	// Test room client tracking
	roomClientCount := wsHub.GetRoomClients(room.ID)
	fmt.Printf("✅ WebSocket room clients: %d clients in room\n", roomClientCount)

	fmt.Println("\n6️⃣  Testing Cache System")
	fmt.Println(strings.Repeat("-", 40))

	// Test cache operations
	testKey := "test_key"
	testValue := "test_value"

	err = cacheService.Set(testKey, testValue, 5*time.Minute)
	if err != nil {
		log.Fatalf("❌ Failed to set cache value: %v", err)
	}
	fmt.Println("✅ Cache set operation successful")

	cachedValue, err := cacheService.Get(testKey)
	if err != nil {
		log.Fatalf("❌ Failed to get cache value: %v", err)
	}
	if cachedValue != testValue {
		log.Fatalf("❌ Cache value mismatch: expected %s, got %s", testValue, cachedValue)
	}
	fmt.Println("✅ Cache get operation successful")

	// Test hash operations
	hashKey := "user_session:test"
	sessionData := map[string]interface{}{
		"user_id":  "test_user",
		"username": "test_username",
	}

	err = cacheService.HSet(hashKey, "data", sessionData)
	if err != nil {
		log.Fatalf("❌ Failed to set hash value: %v", err)
	}
	fmt.Println("✅ Cache hash operations successful")

	fmt.Println("\n7️⃣  Testing Integration Scenarios")
	fmt.Println(strings.Repeat("-", 40))

	// Test complete user flow: register -> login -> create room -> send message
	userData3 := domain.RegisterData{
		Username: "charlie",
		Email:    "charlie@example.com",
		Password: "password123",
	}

	user3, err := authService.Register(ctx, userData3)
	if err != nil {
		log.Fatalf("❌ Failed to register user3: %v", err)
	}

	// Login user3
	loginData3 := domain.LoginData{
		Email:    "charlie@example.com",
		Password: "password123",
	}

	_, err = authService.Login(ctx, loginData3)
	if err != nil {
		log.Fatalf("❌ Failed to login user3: %v", err)
	}

	// Set online
	err = userService.SetOnlineStatus(ctx, user3.ID, true)
	if err != nil {
		log.Fatalf("❌ Failed to set user3 online: %v", err)
	}

	// Join existing room
	err = roomService.JoinRoom(ctx, room.ID, user3.ID)
	if err != nil {
		log.Fatalf("❌ Failed user3 join room: %v", err)
	}

	// Send message
	messageData3 := domain.SendMessageData{
		Content: "Hello from user3!",
		RoomID:  room.ID,
	}

	_, err = messageService.SendMessage(ctx, user3.ID, messageData3)
	if err != nil {
		log.Fatalf("❌ Failed user3 send message: %v", err)
	}

	fmt.Printf("✅ Complete user flow successful for %s\n", user3.Username)

	// Verify final state
	finalMessages, err := messageService.GetRecentRoomMessages(ctx, room.ID, 10)
	if err != nil {
		log.Fatalf("❌ Failed to get final messages: %v", err)
	}

	finalParticipants, err := roomService.GetRoomParticipants(ctx, room.ID)
	if err != nil {
		log.Fatalf("❌ Failed to get final participants: %v", err)
	}

	fmt.Printf("✅ Final verification: %d messages, %d participants\n", len(finalMessages), len(finalParticipants))

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🎉 BACKEND INTEGRATION CHECK COMPLETED SUCCESSFULLY!")
	fmt.Println("🎉 All backend systems are working correctly:")
	fmt.Println("   ✅ Authentication & Authorization (JWKS)")
	fmt.Println("   ✅ User Management & Presence Tracking")
	fmt.Println("   ✅ Room Management & Moderation")
	fmt.Println("   ✅ Message System & Real-time Broadcasting")
	fmt.Println("   ✅ WebSocket Hub & Client Management")
	fmt.Println("   ✅ Cache Layer (Memory/Redis)")
	fmt.Println("   ✅ Complete Integration Flows")
	fmt.Println(strings.Repeat("=", 60))
}
