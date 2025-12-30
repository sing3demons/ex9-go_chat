package cache

import (
	"time"
)

// CacheService defines the interface for cache operations
type CacheService interface {
	Set(key string, value interface{}, expiration time.Duration) error
	Get(key string) (interface{}, error)
	Delete(key string) error
	Exists(key string) (bool, error)
	
	// Pub/Sub operations
	Publish(channel string, message interface{}) error
	Subscribe(channel string) (<-chan interface{}, error)
	
	// Hash operations for sessions
	HSet(key, field string, value interface{}) error
	HGet(key, field string) (interface{}, error)
	HGetAll(key string) (map[string]interface{}, error)
	HDel(key string, fields ...string) error
	
	// Set operations for room participants
	SAdd(key string, members ...interface{}) error
	SRem(key string, members ...interface{}) error
	SMembers(key string) ([]interface{}, error)
	SIsMember(key string, member interface{}) (bool, error)
	
	// Close connection
	Close() error
}