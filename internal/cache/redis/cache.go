package redis

import (
	"chat-backend/internal/cache"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheService struct {
	client *redis.Client
	ctx    context.Context
}

func NewCacheService(host, port, password string, db int) (cache.CacheService, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", host, port),
		Password:     password,
		DB:           db,
		PoolSize:     10,                // Connection pool size
		MinIdleConns: 5,                 // Minimum idle connections
		MaxRetries:   3,                 // Maximum retries for failed commands
		DialTimeout:  5 * time.Second,   // Connection timeout
		ReadTimeout:  3 * time.Second,   // Read timeout
		WriteTimeout: 3 * time.Second,   // Write timeout
	})

	ctx := context.Background()

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &CacheService{
		client: rdb,
		ctx:    ctx,
	}, nil
}

func (c *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
	// Serialize value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	err = c.client.Set(c.ctx, key, data, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache key %s: %w", key, err)
	}

	return nil
}

func (c *CacheService) Get(key string) (interface{}, error) {
	data, err := c.client.Get(c.ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("key not found: %s", key)
		}
		return nil, fmt.Errorf("failed to get cache key %s: %w", key, err)
	}

	var value interface{}
	if err := json.Unmarshal([]byte(data), &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return value, nil
}

func (c *CacheService) Delete(key string) error {
	err := c.client.Del(c.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete cache key %s: %w", key, err)
	}
	return nil
}

func (c *CacheService) Exists(key string) (bool, error) {
	count, err := c.client.Exists(c.ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check if key exists %s: %w", key, err)
	}
	return count > 0, nil
}

func (c *CacheService) Publish(channel string, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = c.client.Publish(c.ctx, channel, data).Err()
	if err != nil {
		return fmt.Errorf("failed to publish to channel %s: %w", channel, err)
	}

	return nil
}

func (c *CacheService) Subscribe(channel string) (<-chan interface{}, error) {
	pubsub := c.client.Subscribe(c.ctx, channel)
	
	// Test subscription
	_, err := pubsub.Receive(c.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to channel %s: %w", channel, err)
	}

	ch := make(chan interface{})
	
	go func() {
		defer close(ch)
		defer pubsub.Close()
		
		for msg := range pubsub.Channel() {
			var value interface{}
			if err := json.Unmarshal([]byte(msg.Payload), &value); err == nil {
				ch <- value
			}
		}
	}()

	return ch, nil
}

// Hash operations
func (c *CacheService) HSet(key, field string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	err = c.client.HSet(c.ctx, key, field, data).Err()
	if err != nil {
		return fmt.Errorf("failed to set hash field %s:%s: %w", key, field, err)
	}

	return nil
}

func (c *CacheService) HGet(key, field string) (interface{}, error) {
	data, err := c.client.HGet(c.ctx, key, field).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("hash field not found: %s:%s", key, field)
		}
		return nil, fmt.Errorf("failed to get hash field %s:%s: %w", key, field, err)
	}

	var value interface{}
	if err := json.Unmarshal([]byte(data), &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return value, nil
}

func (c *CacheService) HGetAll(key string) (map[string]interface{}, error) {
	data, err := c.client.HGetAll(c.ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get all hash fields %s: %w", key, err)
	}

	result := make(map[string]interface{})
	for field, value := range data {
		var unmarshaled interface{}
		if err := json.Unmarshal([]byte(value), &unmarshaled); err == nil {
			result[field] = unmarshaled
		}
	}

	return result, nil
}

func (c *CacheService) HDel(key string, fields ...string) error {
	err := c.client.HDel(c.ctx, key, fields...).Err()
	if err != nil {
		return fmt.Errorf("failed to delete hash fields %s: %w", key, err)
	}
	return nil
}

// Set operations
func (c *CacheService) SAdd(key string, members ...interface{}) error {
	// Convert members to strings
	stringMembers := make([]interface{}, len(members))
	for i, member := range members {
		data, err := json.Marshal(member)
		if err != nil {
			return fmt.Errorf("failed to marshal member: %w", err)
		}
		stringMembers[i] = string(data)
	}

	err := c.client.SAdd(c.ctx, key, stringMembers...).Err()
	if err != nil {
		return fmt.Errorf("failed to add to set %s: %w", key, err)
	}

	return nil
}

func (c *CacheService) SRem(key string, members ...interface{}) error {
	// Convert members to strings
	stringMembers := make([]interface{}, len(members))
	for i, member := range members {
		data, err := json.Marshal(member)
		if err != nil {
			return fmt.Errorf("failed to marshal member: %w", err)
		}
		stringMembers[i] = string(data)
	}

	err := c.client.SRem(c.ctx, key, stringMembers...).Err()
	if err != nil {
		return fmt.Errorf("failed to remove from set %s: %w", key, err)
	}

	return nil
}

func (c *CacheService) SMembers(key string) ([]interface{}, error) {
	members, err := c.client.SMembers(c.ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get set members %s: %w", key, err)
	}

	result := make([]interface{}, len(members))
	for i, member := range members {
		var value interface{}
		if err := json.Unmarshal([]byte(member), &value); err == nil {
			result[i] = value
		}
	}

	return result, nil
}

func (c *CacheService) SIsMember(key string, member interface{}) (bool, error) {
	data, err := json.Marshal(member)
	if err != nil {
		return false, fmt.Errorf("failed to marshal member: %w", err)
	}

	isMember, err := c.client.SIsMember(c.ctx, key, string(data)).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check set membership %s: %w", key, err)
	}

	return isMember, nil
}

func (c *CacheService) Close() error {
	return c.client.Close()
}