package memory

import (
	"chat-backend/internal/cache"
	"fmt"
	"sync"
	"time"
)

type cacheItem struct {
	value      interface{}
	expiration time.Time
}

type CacheService struct {
	data     map[string]cacheItem
	hashes   map[string]map[string]interface{}
	sets     map[string]map[interface{}]bool
	channels map[string][]chan interface{}
	mu       sync.RWMutex
}

func NewCacheService() cache.CacheService {
	service := &CacheService{
		data:     make(map[string]cacheItem),
		hashes:   make(map[string]map[string]interface{}),
		sets:     make(map[string]map[interface{}]bool),
		channels: make(map[string][]chan interface{}),
	}

	// Start cleanup goroutine
	go service.cleanup()

	return service
}

func (c *CacheService) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.data {
			if !item.expiration.IsZero() && now.After(item.expiration) {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}

func (c *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}

	c.data[key] = cacheItem{
		value:      value,
		expiration: exp,
	}

	return nil
}

func (c *CacheService) Get(key string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.data[key]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	// Check expiration
	if !item.expiration.IsZero() && time.Now().After(item.expiration) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return item.value, nil
}

func (c *CacheService) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
	return nil
}

func (c *CacheService) Exists(key string) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.data[key]
	if !exists {
		return false, nil
	}

	// Check expiration
	if !item.expiration.IsZero() && time.Now().After(item.expiration) {
		return false, nil
	}

	return true, nil
}

func (c *CacheService) Publish(channel string, message interface{}) error {
	c.mu.RLock()
	subscribers, exists := c.channels[channel]
	c.mu.RUnlock()

	if !exists {
		return nil // No subscribers
	}

	// Send to all subscribers
	for _, ch := range subscribers {
		select {
		case ch <- message:
		default:
			// Channel is full, skip
		}
	}

	return nil
}

func (c *CacheService) Subscribe(channel string) (<-chan interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch := make(chan interface{}, 100) // Buffered channel

	if c.channels[channel] == nil {
		c.channels[channel] = make([]chan interface{}, 0)
	}

	c.channels[channel] = append(c.channels[channel], ch)

	return ch, nil
}

// Hash operations
func (c *CacheService) HSet(key, field string, value interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.hashes[key] == nil {
		c.hashes[key] = make(map[string]interface{})
	}

	c.hashes[key][field] = value
	return nil
}

func (c *CacheService) HGet(key, field string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hash, exists := c.hashes[key]
	if !exists {
		return nil, fmt.Errorf("hash not found: %s", key)
	}

	value, exists := hash[field]
	if !exists {
		return nil, fmt.Errorf("hash field not found: %s:%s", key, field)
	}

	return value, nil
}

func (c *CacheService) HGetAll(key string) (map[string]interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hash, exists := c.hashes[key]
	if !exists {
		return make(map[string]interface{}), nil
	}

	// Return a copy
	result := make(map[string]interface{})
	for k, v := range hash {
		result[k] = v
	}

	return result, nil
}

func (c *CacheService) HDel(key string, fields ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	hash, exists := c.hashes[key]
	if !exists {
		return nil
	}

	for _, field := range fields {
		delete(hash, field)
	}

	return nil
}

// Set operations
func (c *CacheService) SAdd(key string, members ...interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.sets[key] == nil {
		c.sets[key] = make(map[interface{}]bool)
	}

	for _, member := range members {
		c.sets[key][member] = true
	}

	return nil
}

func (c *CacheService) SRem(key string, members ...interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	set, exists := c.sets[key]
	if !exists {
		return nil
	}

	for _, member := range members {
		delete(set, member)
	}

	return nil
}

func (c *CacheService) SMembers(key string) ([]interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	set, exists := c.sets[key]
	if !exists {
		return []interface{}{}, nil
	}

	members := make([]interface{}, 0, len(set))
	for member := range set {
		members = append(members, member)
	}

	return members, nil
}

func (c *CacheService) SIsMember(key string, member interface{}) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	set, exists := c.sets[key]
	if !exists {
		return false, nil
	}

	return set[member], nil
}

func (c *CacheService) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Close all subscription channels
	for _, subscribers := range c.channels {
		for _, ch := range subscribers {
			close(ch)
		}
	}

	// Clear all data
	c.data = make(map[string]cacheItem)
	c.hashes = make(map[string]map[string]interface{})
	c.sets = make(map[string]map[interface{}]bool)
	c.channels = make(map[string][]chan interface{})

	return nil
}

// Helper methods for testing
func (c *CacheService) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]cacheItem)
	c.hashes = make(map[string]map[string]interface{})
	c.sets = make(map[string]map[interface{}]bool)
}
