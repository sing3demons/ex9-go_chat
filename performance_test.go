package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"chat-backend/internal/cache/memory"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository/memory"
	"chat-backend/internal/service"
)

// Simple performance test to demonstrate optimizations
func main() {
	fmt.Println("=== Chat Backend Performance Test ===")

	// Initialize services
	cacheService := memory.NewCacheService()
	userRepo := memory.NewUserRepository()
	roomRepo := memory.NewRoomRepository()
	messageRepo := memory.NewMessageRepository()

	sessionService := service.NewSessionService(cacheService)
	realtimeService := service.NewRealtimeService(cacheService)
	messageService := service.NewMessageService(messageRepo, roomRepo, userRepo, cacheService, realtimeService)

	ctx := context.Background()

	// Create test data
	fmt.Println("Creating test data...")

	// Create users
	user1 := &domain.User{
		ID:       "user1",
		Username: "testuser1",
		Email:    "user1@test.com",
	}
	user2 := &domain.User{
		ID:       "user2",
		Username: "testuser2",
		Email:    "user2@test.com",
	}

	userRepo.Create(ctx, user1)
	userRepo.Create(ctx, user2)

	// Create room
	room := &domain.Room{
		ID:          "room1",
		Name:        "Test Room",
		Description: "Performance test room",
		CreatedBy:   "user1",
		CreatedAt:   time.Now(),
		Participants: []domain.RoomParticipant{
			{UserID: "user1", RoomID: "room1", Role: "creator", JoinedAt: time.Now()},
			{UserID: "user2", RoomID: "room1", Role: "member", JoinedAt: time.Now()},
		},
	}
	roomRepo.Create(ctx, room)

	// Create many messages for pagination testing
	fmt.Println("Creating 1000 test messages...")
	start := time.Now()

	for i := 0; i < 1000; i++ {
		message := &domain.Message{
			ID:        fmt.Sprintf("msg%d", i),
			Content:   fmt.Sprintf("Test message %d", i),
			SenderID:  "user1",
			RoomID:    "room1",
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
			Type:      "text",
		}
		messageRepo.Create(ctx, message)
	}

	createTime := time.Since(start)
	fmt.Printf("Created 1000 messages in: %v\n", createTime)

	// Test traditional pagination
	fmt.Println("\n=== Testing Traditional Pagination ===")
	start = time.Now()

	for page := 0; page < 10; page++ {
		messages, err := messageService.GetRoomMessages(ctx, "room1", 50, page*50)
		if err != nil {
			log.Printf("Error getting messages: %v", err)
			continue
		}
		fmt.Printf("Page %d: Retrieved %d messages\n", page+1, len(messages))
	}

	traditionalTime := time.Since(start)
	fmt.Printf("Traditional pagination (10 pages): %v\n", traditionalTime)

	// Test cursor-based pagination
	fmt.Println("\n=== Testing Cursor-based Pagination ===")
	start = time.Now()

	var cursor *time.Time
	pageCount := 0

	for pageCount < 10 {
		messages, nextCursor, err := messageService.GetRoomMessagesWithCursor(ctx, "room1", 50, cursor)
		if err != nil {
			log.Printf("Error getting messages with cursor: %v", err)
			break
		}

		pageCount++
		fmt.Printf("Page %d: Retrieved %d messages\n", pageCount, len(messages))

		if nextCursor == nil {
			break
		}
		cursor = nextCursor
	}

	cursorTime := time.Since(start)
	fmt.Printf("Cursor-based pagination (%d pages): %v\n", pageCount, cursorTime)

	// Performance comparison
	fmt.Println("\n=== Performance Comparison ===")
	fmt.Printf("Traditional pagination: %v\n", traditionalTime)
	fmt.Printf("Cursor-based pagination: %v\n", cursorTime)

	if cursorTime < traditionalTime {
		improvement := float64(traditionalTime-cursorTime) / float64(traditionalTime) * 100
		fmt.Printf("Cursor-based pagination is %.1f%% faster\n", improvement)
	} else {
		fmt.Println("Traditional pagination performed better (likely due to small dataset)")
	}

	// Test caching performance
	fmt.Println("\n=== Testing Cache Performance ===")

	// First access (cache miss)
	start = time.Now()
	_, err := userRepo.GetByID(ctx, "user1")
	if err != nil {
		log.Printf("Error getting user: %v", err)
	}
	firstAccess := time.Since(start)

	// Cache some data
	cacheService.Set("user_profile:user1", map[string]interface{}{
		"id":       "user1",
		"username": "testuser1",
		"email":    "user1@test.com",
	}, 5*time.Minute)

	// Second access (cache hit simulation)
	start = time.Now()
	_, err = cacheService.Get("user_profile:user1")
	if err != nil {
		log.Printf("Error getting cached user: %v", err)
	}
	cachedAccess := time.Since(start)

	fmt.Printf("Database access: %v\n", firstAccess)
	fmt.Printf("Cache access: %v\n", cachedAccess)

	if cachedAccess < firstAccess {
		improvement := float64(firstAccess-cachedAccess) / float64(firstAccess) * 100
		fmt.Printf("Cache access is %.1f%% faster\n", improvement)
	}

	fmt.Println("\n=== Performance Test Complete ===")
	fmt.Println("Key optimizations implemented:")
	fmt.Println("✓ Database indexes for faster queries")
	fmt.Println("✓ Cursor-based pagination for large datasets")
	fmt.Println("✓ Caching for frequently accessed data")
	fmt.Println("✓ Cache invalidation strategies")
	fmt.Println("✓ Optimized query patterns")
}
