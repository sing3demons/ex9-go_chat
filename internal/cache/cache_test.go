package cache_test

import (
	"testing"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/cache/memory"
	"chat-backend/internal/cache/redis"
)

// TestCacheService tests both memory and Redis cache implementations
func TestCacheService(t *testing.T) {
	// Test with memory cache
	t.Run("MemoryCache", func(t *testing.T) {
		cacheService := memory.NewCacheService()
		defer cacheService.Close()
		testCacheOperations(t, cacheService)
	})

	// Test with Redis cache (only if Redis is available)
	t.Run("RedisCache", func(t *testing.T) {
		// Try to connect to Redis
		redisCache, err := redis.NewCacheService("localhost", "6379", "", 0)
		if err != nil {
			t.Skipf("Redis not available, skipping Redis tests: %v", err)
			return
		}
		defer redisCache.Close()
		testCacheOperations(t, redisCache)
	})
}

func testCacheOperations(t *testing.T, cacheService cache.CacheService) {
	timestamp := time.Now().Format("20060102150405")
	
	// Test basic Set/Get operations
	t.Run("SetGet", func(t *testing.T) {
		key := "test_key_" + timestamp
		value := "test_value"

		// Set value
		err := cacheService.Set(key, value, time.Hour)
		if err != nil {
			t.Fatalf("Failed to set cache value: %v", err)
		}

		// Get value
		retrieved, err := cacheService.Get(key)
		if err != nil {
			t.Fatalf("Failed to get cache value: %v", err)
		}

		if retrieved != value {
			t.Errorf("Expected %v, got %v", value, retrieved)
		}

		// Clean up
		cacheService.Delete(key)
	})

	// Test expiration
	t.Run("Expiration", func(t *testing.T) {
		key := "expire_key_" + timestamp
		value := "expire_value"

		// Set value with short expiration
		err := cacheService.Set(key, value, 100*time.Millisecond)
		if err != nil {
			t.Fatalf("Failed to set cache value: %v", err)
		}

		// Wait for expiration
		time.Sleep(200 * time.Millisecond)

		// Try to get expired value
		_, err = cacheService.Get(key)
		if err == nil {
			t.Error("Expected error for expired key, but got none")
		}
	})

	// Test Delete operation
	t.Run("Delete", func(t *testing.T) {
		key := "delete_key_" + timestamp
		value := "delete_value"

		// Set value
		err := cacheService.Set(key, value, time.Hour)
		if err != nil {
			t.Fatalf("Failed to set cache value: %v", err)
		}

		// Delete value
		err = cacheService.Delete(key)
		if err != nil {
			t.Fatalf("Failed to delete cache value: %v", err)
		}

		// Try to get deleted value
		_, err = cacheService.Get(key)
		if err == nil {
			t.Error("Expected error for deleted key, but got none")
		}
	})

	// Test Exists operation
	t.Run("Exists", func(t *testing.T) {
		key := "exists_key_" + timestamp
		value := "exists_value"

		// Check non-existent key
		exists, err := cacheService.Exists(key)
		if err != nil {
			t.Fatalf("Failed to check key existence: %v", err)
		}
		if exists {
			t.Error("Expected key to not exist, but it does")
		}

		// Set value
		err = cacheService.Set(key, value, time.Hour)
		if err != nil {
			t.Fatalf("Failed to set cache value: %v", err)
		}

		// Check existing key
		exists, err = cacheService.Exists(key)
		if err != nil {
			t.Fatalf("Failed to check key existence: %v", err)
		}
		if !exists {
			t.Error("Expected key to exist, but it doesn't")
		}

		// Clean up
		cacheService.Delete(key)
	})

	// Test Hash operations
	t.Run("HashOperations", func(t *testing.T) {
		key := "hash_key_" + timestamp
		field1 := "field1"
		value1 := "value1"
		field2 := "field2"
		value2 := "value2"

		// Set hash fields
		err := cacheService.HSet(key, field1, value1)
		if err != nil {
			t.Fatalf("Failed to set hash field: %v", err)
		}

		err = cacheService.HSet(key, field2, value2)
		if err != nil {
			t.Fatalf("Failed to set hash field: %v", err)
		}

		// Get hash field
		retrieved, err := cacheService.HGet(key, field1)
		if err != nil {
			t.Fatalf("Failed to get hash field: %v", err)
		}

		if retrieved != value1 {
			t.Errorf("Expected %v, got %v", value1, retrieved)
		}

		// Get all hash fields
		allFields, err := cacheService.HGetAll(key)
		if err != nil {
			t.Fatalf("Failed to get all hash fields: %v", err)
		}

		if len(allFields) != 2 {
			t.Errorf("Expected 2 fields, got %d", len(allFields))
		}

		// Delete hash field
		err = cacheService.HDel(key, field1)
		if err != nil {
			t.Fatalf("Failed to delete hash field: %v", err)
		}

		// Try to get deleted field
		_, err = cacheService.HGet(key, field1)
		if err == nil {
			t.Error("Expected error for deleted hash field, but got none")
		}

		// Clean up
		cacheService.Delete(key)
	})

	// Test Set operations
	t.Run("SetOperations", func(t *testing.T) {
		key := "set_key_" + timestamp
		member1 := "member1"
		member2 := "member2"

		// Add members to set
		err := cacheService.SAdd(key, member1, member2)
		if err != nil {
			t.Fatalf("Failed to add set members: %v", err)
		}

		// Check membership
		isMember, err := cacheService.SIsMember(key, member1)
		if err != nil {
			t.Fatalf("Failed to check set membership: %v", err)
		}
		if !isMember {
			t.Error("Expected member1 to be in set, but it's not")
		}

		// Get all members
		members, err := cacheService.SMembers(key)
		if err != nil {
			t.Fatalf("Failed to get set members: %v", err)
		}

		if len(members) != 2 {
			t.Errorf("Expected 2 members, got %d", len(members))
		}

		// Remove member
		err = cacheService.SRem(key, member1)
		if err != nil {
			t.Fatalf("Failed to remove set member: %v", err)
		}

		// Check membership after removal
		isMember, err = cacheService.SIsMember(key, member1)
		if err != nil {
			t.Fatalf("Failed to check set membership: %v", err)
		}
		if isMember {
			t.Error("Expected member1 to not be in set, but it is")
		}

		// Clean up
		cacheService.Delete(key)
	})

	// Test Pub/Sub operations
	t.Run("PubSub", func(t *testing.T) {
		channel := "test_channel_" + timestamp
		message := "test_message"

		// Subscribe to channel
		eventChan, err := cacheService.Subscribe(channel)
		if err != nil {
			t.Fatalf("Failed to subscribe to channel: %v", err)
		}

		// Publish message
		go func() {
			time.Sleep(100 * time.Millisecond) // Give subscriber time to be ready
			err := cacheService.Publish(channel, message)
			if err != nil {
				t.Errorf("Failed to publish message: %v", err)
			}
		}()

		// Wait for message
		select {
		case received := <-eventChan:
			if received != message {
				t.Errorf("Expected %v, got %v", message, received)
			}
		case <-time.After(5 * time.Second):
			t.Error("Timeout waiting for published message")
		}
	})
}

// TestSessionService tests session management with cache
func TestSessionService(t *testing.T) {
	// This would test the SessionService we created
	// For now, we'll just ensure the cache service works
	cacheService := memory.NewCacheService()
	defer cacheService.Close()

	// Test session-like operations
	sessionKey := "session:socket123"
	sessionData := map[string]interface{}{
		"user_id":   "user123",
		"socket_id": "socket123",
		"room_id":   "room456",
	}

	// Store session
	err := cacheService.Set(sessionKey, sessionData, time.Hour)
	if err != nil {
		t.Fatalf("Failed to store session: %v", err)
	}

	// Retrieve session
	retrieved, err := cacheService.Get(sessionKey)
	if err != nil {
		t.Fatalf("Failed to retrieve session: %v", err)
	}

	// Verify session data
	sessionMap, ok := retrieved.(map[string]interface{})
	if !ok {
		t.Fatal("Retrieved session data is not a map")
	}

	if sessionMap["user_id"] != "user123" {
		t.Errorf("Expected user_id to be user123, got %v", sessionMap["user_id"])
	}
}
