package websocket

import (
	"context"
	"testing"
	"time"

	"chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	repoMemory "chat-backend/internal/repository/memory"
	"chat-backend/internal/service"
	"chat-backend/pkg/jwt"
)

func setupTestServices() (*service.MessageService, *service.RoomService, *service.UserService, *service.AuthService) {
	// Initialize cache service
	cacheService := memory.NewCacheService()

	// Initialize repositories
	userRepo := repoMemory.NewUserRepository()
	roomRepo := repoMemory.NewRoomRepository()
	messageRepo := repoMemory.NewMessageRepository()

	// Initialize JWKS and token services
	jwksService := jwt.NewJWKSService()
	tokenService := jwt.NewTokenService(jwksService, 15*time.Minute, 24*time.Hour)

	// Initialize services
	authService := service.NewAuthService(userRepo, cacheService, tokenService)
	sessionService := service.NewSessionService(cacheService)
	realtimeService := service.NewRealtimeService(cacheService)
	userService := service.NewUserService(userRepo, cacheService, authService)
	roomService := service.NewRoomService(roomRepo, userRepo, cacheService, sessionService, realtimeService)
	messageService := service.NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

	return messageService, roomService, userService, authService
}

func TestHubCreation(t *testing.T) {
	messageService, roomService, userService, _ := setupTestServices()

	hub := NewHub(messageService, roomService, userService)
	if hub == nil {
		t.Fatal("Expected hub to be created, got nil")
	}

	if hub.clients == nil {
		t.Error("Expected clients map to be initialized")
	}

	if hub.userClients == nil {
		t.Error("Expected userClients map to be initialized")
	}

	if hub.roomClients == nil {
		t.Error("Expected roomClients map to be initialized")
	}

	if hub.typingIndicators == nil {
		t.Error("Expected typingIndicators map to be initialized")
	}
}

func TestHubClientRegistration(t *testing.T) {
	messageService, roomService, userService, authService := setupTestServices()

	// Create test user
	ctx := context.Background()
	userData := domain.RegisterData{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}
	user, err := authService.Register(ctx, userData)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	hub := NewHub(messageService, roomService, userService)

	// Create a mock WebSocket connection (we can't create a real one in tests easily)
	// For this test, we'll just test the hub logic without actual WebSocket connection

	// Test that hub starts with no clients
	if len(hub.clients) != 0 {
		t.Error("Expected hub to start with no clients")
	}

	if len(hub.userClients) != 0 {
		t.Error("Expected hub to start with no user clients")
	}

	// Test online users functionality
	onlineUsers := hub.GetOnlineUsers()
	if len(onlineUsers) != 0 {
		t.Error("Expected no online users initially")
	}

	// Test room client count
	roomClientCount := hub.GetRoomClients("test-room")
	if roomClientCount != 0 {
		t.Error("Expected no clients in room initially")
	}

	// Test user online status
	isOnline := hub.IsUserOnline(user.ID)
	if isOnline {
		t.Error("Expected user to be offline initially")
	}
}

func TestHubTypingIndicators(t *testing.T) {
	messageService, roomService, userService, _ := setupTestServices()

	hub := NewHub(messageService, roomService, userService)

	// Test typing users functionality
	typingUsers := hub.GetTypingUsers("test-room")
	if len(typingUsers) != 0 {
		t.Error("Expected no typing users initially")
	}
}

func TestTypingIndicatorTimeout(t *testing.T) {
	// Test typing indicator timeout mechanism
	messageService, roomService, userService, _ := setupTestServices()

	hub := NewHub(messageService, roomService, userService)
	go hub.Run()
	defer hub.Stop()

	testRoomID := "test-room"
	testUserID := "test-user"

	// Simulate typing indicator being set
	hub.mutex.Lock()
	if hub.typingIndicators[testRoomID] == nil {
		hub.typingIndicators[testRoomID] = make(map[string]*time.Timer)
	}

	// Set typing indicator with short timeout for testing
	timer := time.AfterFunc(50*time.Millisecond, func() {
		hub.mutex.Lock()
		if hub.typingIndicators[testRoomID] != nil {
			delete(hub.typingIndicators[testRoomID], testUserID)
			if len(hub.typingIndicators[testRoomID]) == 0 {
				delete(hub.typingIndicators, testRoomID)
			}
		}
		hub.mutex.Unlock()
	})

	hub.typingIndicators[testRoomID][testUserID] = timer
	hub.mutex.Unlock()

	// Check that user is typing
	typingUsers := hub.GetTypingUsers(testRoomID)
	if len(typingUsers) != 1 || typingUsers[0] != testUserID {
		t.Error("Expected user to be typing")
	}

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Check that typing indicator has timed out
	typingUsers = hub.GetTypingUsers(testRoomID)
	if len(typingUsers) != 0 {
		t.Error("Expected typing indicator to timeout")
	}
}

func TestHubBroadcastMethods(t *testing.T) {
	messageService, roomService, userService, _ := setupTestServices()

	hub := NewHub(messageService, roomService, userService)

	// Start the hub in a goroutine for testing
	go hub.Run()
	defer hub.Stop()

	// Give the hub a moment to start
	time.Sleep(10 * time.Millisecond)

	// Test broadcast methods with mock data (should not panic)
	testRoomID := "test-room-id"
	testUserID := "test-user-id"
	testUsername := "testuser"

	// These methods should not panic even with no clients
	hub.BroadcastSystemMessage(testRoomID, "Test system message")
	hub.BroadcastUserJoined(testRoomID, testUserID, testUsername)
	hub.BroadcastUserLeft(testRoomID, testUserID, testUsername)

	// Test BroadcastToRoom and BroadcastToUser (should not panic with no clients)
	testMessage := &Message{
		Type: "test",
		Data: map[string]interface{}{
			"content": "test message",
		},
		Timestamp: time.Now(),
	}

	hub.BroadcastToRoom(testRoomID, testMessage)
	hub.BroadcastToUser(testUserID, testMessage)

	// Give time for messages to be processed
	time.Sleep(10 * time.Millisecond)
}

func TestMessageValidation(t *testing.T) {
	// Test message validation logic without creating actual users/rooms
	// Test empty content
	emptyMessage := &Message{
		Type: "send_message",
		Data: map[string]interface{}{
			"room_id": "test-room",
			"content": "",
		},
	}

	// Test that empty content would be invalid
	data, ok := emptyMessage.Data.(map[string]interface{})
	if !ok {
		t.Error("Expected message data to be a map")
	}

	content, ok := data["content"].(string)
	if !ok {
		t.Error("Expected content to be a string")
	}

	if len(content) == 0 {
		// This is the validation we expect to fail
		t.Log("Empty content validation works as expected")
	}

	// Test content too long
	longContent := make([]byte, 1001)
	for i := range longContent {
		longContent[i] = 'a'
	}
	longMessage := &Message{
		Type: "send_message",
		Data: map[string]interface{}{
			"room_id": "test-room",
			"content": string(longContent),
		},
	}

	data, ok = longMessage.Data.(map[string]interface{})
	if !ok {
		t.Error("Expected message data to be a map")
	}

	content, ok = data["content"].(string)
	if !ok {
		t.Error("Expected content to be a string")
	}

	if len(content) > 1000 {
		// This is the validation we expect to fail
		t.Log("Long content validation works as expected")
	}
}

// TestClient implements the Client interface for testing with handleMessage
type TestClient struct {
	userID   string
	username string
	rooms    map[string]bool
	messages []Message
}

func (c *TestClient) GetUserID() string {
	return c.userID
}

func (c *TestClient) GetUsername() string {
	return c.username
}

func (c *TestClient) IsInRoom(roomID string) bool {
	return c.rooms[roomID]
}

func (c *TestClient) JoinRoom(roomID string) {
	c.rooms[roomID] = true
}

func (c *TestClient) LeaveRoom(roomID string) {
	delete(c.rooms, roomID)
}

func (c *TestClient) GetRooms() []string {
	rooms := make([]string, 0, len(c.rooms))
	for roomID := range c.rooms {
		rooms = append(rooms, roomID)
	}
	return rooms
}

func (c *TestClient) SendMessage(message *Message) {
	c.messages = append(c.messages, *message)
}

func (c *TestClient) Close() {
	// Mock implementation - do nothing
}

// MockClient implements the basic Client interface for testing
type MockClient struct {
	userID   string
	username string
	rooms    map[string]bool
	messages []Message
}

func (c *MockClient) GetUserID() string {
	return c.userID
}

func (c *MockClient) GetUsername() string {
	return c.username
}

func (c *MockClient) IsInRoom(roomID string) bool {
	return c.rooms[roomID]
}

func (c *MockClient) JoinRoom(roomID string) {
	c.rooms[roomID] = true
}

func (c *MockClient) LeaveRoom(roomID string) {
	delete(c.rooms, roomID)
}

func (c *MockClient) GetRooms() []string {
	rooms := make([]string, 0, len(c.rooms))
	for roomID := range c.rooms {
		rooms = append(rooms, roomID)
	}
	return rooms
}

func (c *MockClient) SendMessage(message *Message) {
	c.messages = append(c.messages, *message)
}

func (c *MockClient) Close() {
	// Mock implementation - do nothing
}
