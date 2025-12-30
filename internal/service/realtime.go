package service

import (
	"context"
	"fmt"
	"log"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
)

type RealtimeService struct {
	cacheService cache.CacheService
}

func NewRealtimeService(cacheService cache.CacheService) *RealtimeService {
	return &RealtimeService{
		cacheService: cacheService,
	}
}

// BroadcastMessage publishes a message to all participants in a room
func (r *RealtimeService) BroadcastMessage(ctx context.Context, roomID string, message *domain.Message) error {
	// Create message event
	messageEvent := map[string]interface{}{
		"type":    "message",
		"room_id": roomID,
		"message": message,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, messageEvent); err != nil {
		return fmt.Errorf("failed to broadcast message: %w", err)
	}

	return nil
}

// BroadcastTypingIndicator publishes typing status to room participants
func (r *RealtimeService) BroadcastTypingIndicator(ctx context.Context, roomID, userID string, isTyping bool) error {
	// Create typing event
	typingEvent := map[string]interface{}{
		"type":      "typing",
		"room_id":   roomID,
		"user_id":   userID,
		"is_typing": isTyping,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, typingEvent); err != nil {
		return fmt.Errorf("failed to broadcast typing indicator: %w", err)
	}

	return nil
}

// BroadcastUserJoined publishes user joined event to room participants
func (r *RealtimeService) BroadcastUserJoined(ctx context.Context, roomID, userID string) error {
	// Create user joined event
	joinEvent := map[string]interface{}{
		"type":    "user_joined",
		"room_id": roomID,
		"user_id": userID,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, joinEvent); err != nil {
		return fmt.Errorf("failed to broadcast user joined: %w", err)
	}

	return nil
}

// BroadcastUserLeft publishes user left event to room participants
func (r *RealtimeService) BroadcastUserLeft(ctx context.Context, roomID, userID string) error {
	// Create user left event
	leftEvent := map[string]interface{}{
		"type":    "user_left",
		"room_id": roomID,
		"user_id": userID,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, leftEvent); err != nil {
		return fmt.Errorf("failed to broadcast user left: %w", err)
	}

	return nil
}

// BroadcastPresenceUpdate publishes user online/offline status
func (r *RealtimeService) BroadcastPresenceUpdate(ctx context.Context, userID string, isOnline bool) error {
	// Create presence event
	presenceEvent := map[string]interface{}{
		"type":      "presence",
		"user_id":   userID,
		"is_online": isOnline,
	}

	// Publish to global presence channel
	presenceChannel := "presence"
	if err := r.cacheService.Publish(presenceChannel, presenceEvent); err != nil {
		return fmt.Errorf("failed to broadcast presence update: %w", err)
	}

	return nil
}

// BroadcastRoomMuted publishes room muted/unmuted event
func (r *RealtimeService) BroadcastRoomMuted(ctx context.Context, roomID string, isMuted bool, moderatorID string) error {
	// Create room muted event
	muteEvent := map[string]interface{}{
		"type":         "room_muted",
		"room_id":      roomID,
		"is_muted":     isMuted,
		"moderator_id": moderatorID,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, muteEvent); err != nil {
		return fmt.Errorf("failed to broadcast room muted: %w", err)
	}

	return nil
}

// BroadcastUserKicked publishes user kicked event
func (r *RealtimeService) BroadcastUserKicked(ctx context.Context, roomID, kickedUserID, moderatorID string) error {
	// Create user kicked event
	kickEvent := map[string]interface{}{
		"type":           "user_kicked",
		"room_id":        roomID,
		"kicked_user_id": kickedUserID,
		"moderator_id":   moderatorID,
	}

	// Publish to room channel
	roomChannel := fmt.Sprintf("room:%s", roomID)
	if err := r.cacheService.Publish(roomChannel, kickEvent); err != nil {
		return fmt.Errorf("failed to broadcast user kicked: %w", err)
	}

	return nil
}

// SubscribeToRoom subscribes to room events
func (r *RealtimeService) SubscribeToRoom(ctx context.Context, roomID string) (<-chan interface{}, error) {
	roomChannel := fmt.Sprintf("room:%s", roomID)
	
	eventChan, err := r.cacheService.Subscribe(roomChannel)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to room %s: %w", roomID, err)
	}

	return eventChan, nil
}

// SubscribeToPresence subscribes to global presence events
func (r *RealtimeService) SubscribeToPresence(ctx context.Context) (<-chan interface{}, error) {
	presenceChannel := "presence"
	
	eventChan, err := r.cacheService.Subscribe(presenceChannel)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to presence: %w", err)
	}

	return eventChan, nil
}

// StartEventProcessor starts processing events for a specific room
func (r *RealtimeService) StartEventProcessor(ctx context.Context, roomID string, handler func(event interface{})) error {
	eventChan, err := r.SubscribeToRoom(ctx, roomID)
	if err != nil {
		return err
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Event processor panic for room %s: %v", roomID, r)
			}
		}()

		for {
			select {
			case event, ok := <-eventChan:
				if !ok {
					log.Printf("Event channel closed for room %s", roomID)
					return
				}
				
				// Handle the event
				handler(event)
				
			case <-ctx.Done():
				log.Printf("Event processor stopped for room %s", roomID)
				return
			}
		}
	}()

	return nil
}

// StartPresenceProcessor starts processing global presence events
func (r *RealtimeService) StartPresenceProcessor(ctx context.Context, handler func(event interface{})) error {
	eventChan, err := r.SubscribeToPresence(ctx)
	if err != nil {
		return err
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Presence processor panic: %v", r)
			}
		}()

		for {
			select {
			case event, ok := <-eventChan:
				if !ok {
					log.Printf("Presence channel closed")
					return
				}
				
				// Handle the event
				handler(event)
				
			case <-ctx.Done():
				log.Printf("Presence processor stopped")
				return
			}
		}
	}()

	return nil
}