package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
)

type MessageService struct {
	messageRepo     repository.MessageRepository
	roomRepo        repository.RoomRepository
	userRepo        repository.UserRepository
	cacheService    cache.CacheService
	realtimeService *RealtimeService
}

func NewMessageService(
	messageRepo repository.MessageRepository,
	roomRepo repository.RoomRepository,
	userRepo repository.UserRepository,
	cacheService cache.CacheService,
	realtimeService *RealtimeService,
) *MessageService {
	return &MessageService{
		messageRepo:     messageRepo,
		roomRepo:        roomRepo,
		userRepo:        userRepo,
		cacheService:    cacheService,
		realtimeService: realtimeService,
	}
}

// SendMessage sends a message to a room
func (s *MessageService) SendMessage(ctx context.Context, senderID string, data domain.SendMessageData) (*domain.Message, error) {
	// Verify sender exists
	_, err := s.userRepo.GetByID(ctx, senderID)
	if err != nil {
		return nil, fmt.Errorf("sender not found: %w", err)
	}

	// Verify room exists and get room details
	room, err := s.roomRepo.GetByID(ctx, data.RoomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Check if sender is a participant in the room
	if !room.IsParticipant(senderID) {
		return nil, fmt.Errorf("sender is not a participant in this room")
	}

	// Check if room is muted and sender is not a moderator
	if room.IsMuted && !room.CanModerate(senderID) {
		return nil, fmt.Errorf("room is muted, only moderators can send messages")
	}

	// Create message
	message := domain.NewTextMessage(data.Content, senderID, data.RoomID)

	// Save to database
	if err := s.messageRepo.Create(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	// Broadcast message to room participants
	if err := s.realtimeService.BroadcastMessage(ctx, data.RoomID, message); err != nil {
		fmt.Printf("Warning: failed to broadcast message: %v\n", err)
	}

	return message, nil
}

// SendSystemMessage sends a system message to a room
func (s *MessageService) SendSystemMessage(ctx context.Context, roomID, content string) (*domain.Message, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Create system message
	message := domain.NewSystemMessage(content, roomID)

	// Save to database
	if err := s.messageRepo.Create(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to save system message: %w", err)
	}

	// Broadcast system message to room participants
	if err := s.realtimeService.BroadcastMessage(ctx, roomID, message); err != nil {
		fmt.Printf("Warning: failed to broadcast system message: %v\n", err)
	}

	return message, nil
}

// GetMessage retrieves a message by ID
func (s *MessageService) GetMessage(ctx context.Context, messageID string) (*domain.Message, error) {
	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return message, nil
}

// GetRoomMessages retrieves messages from a room with pagination
func (s *MessageService) GetRoomMessages(ctx context.Context, roomID string, limit, offset int) ([]*domain.Message, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Set default limit if not provided
	if limit <= 0 {
		limit = 50
	}

	// Ensure limit doesn't exceed maximum
	if limit > 100 {
		limit = 100
	}

	messages, err := s.messageRepo.GetByRoomID(ctx, roomID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get room messages: %w", err)
	}

	return messages, nil
}

// GetRoomMessagesWithCursor retrieves messages from a room using cursor-based pagination for better performance
func (s *MessageService) GetRoomMessagesWithCursor(ctx context.Context, roomID string, limit int, cursor *time.Time) ([]*domain.Message, *time.Time, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, nil, fmt.Errorf("room not found: %w", err)
	}

	// Set default limit if not provided
	if limit <= 0 {
		limit = 50
	}

	// Ensure limit doesn't exceed maximum
	if limit > 100 {
		limit = 100
	}

	messages, nextCursor, err := s.messageRepo.GetByRoomIDWithCursor(ctx, roomID, limit, cursor)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get room messages with cursor: %w", err)
	}

	return messages, nextCursor, nil
}

// GetRecentRoomMessages retrieves the most recent messages from a room
func (s *MessageService) GetRecentRoomMessages(ctx context.Context, roomID string, limit int) ([]*domain.Message, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Set default limit if not provided
	if limit <= 0 {
		limit = 50
	}

	// Ensure limit doesn't exceed maximum
	if limit > 100 {
		limit = 100
	}

	messages, err := s.messageRepo.GetRecentByRoomID(ctx, roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent room messages: %w", err)
	}

	return messages, nil
}

// GetRoomHistory retrieves message history for a room (alias for GetRecentRoomMessages)
func (s *MessageService) GetRoomHistory(ctx context.Context, roomID string, limit int) ([]*domain.Message, error) {
	return s.GetRecentRoomMessages(ctx, roomID, limit)
}

// UpdateMessage updates a message (only sender can update their own messages)
func (s *MessageService) UpdateMessage(ctx context.Context, messageID, userID, newContent string) (*domain.Message, error) {
	// Get existing message
	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("message not found: %w", err)
	}

	// Check if user is the sender
	if message.SenderID != userID {
		return nil, fmt.Errorf("only the sender can update their message")
	}

	// Don't allow updating system messages
	if message.IsSystemMessage() {
		return nil, fmt.Errorf("system messages cannot be updated")
	}

	// Update message content
	message.Content = newContent

	// Save changes
	if err := s.messageRepo.Update(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to update message: %w", err)
	}

	// Broadcast updated message
	if err := s.realtimeService.BroadcastMessage(ctx, message.RoomID, message); err != nil {
		fmt.Printf("Warning: failed to broadcast updated message: %v\n", err)
	}

	return message, nil
}

// DeleteMessage deletes a message (sender or room moderator can delete)
func (s *MessageService) DeleteMessage(ctx context.Context, messageID, userID string) error {
	// Get existing message
	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return fmt.Errorf("message not found: %w", err)
	}

	// Get room to check permissions
	room, err := s.roomRepo.GetByID(ctx, message.RoomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// Check if user can delete the message (sender or moderator)
	canDelete := message.SenderID == userID || room.CanModerate(userID)
	if !canDelete {
		return fmt.Errorf("only the sender or room moderators can delete messages")
	}

	// Delete message
	if err := s.messageRepo.Delete(ctx, messageID); err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	// Send system message about deletion (if deleted by moderator)
	if message.SenderID != userID {
		systemMessage := fmt.Sprintf("A message was deleted by a moderator")
		if _, err := s.SendSystemMessage(ctx, message.RoomID, systemMessage); err != nil {
			fmt.Printf("Warning: failed to send deletion system message: %v\n", err)
		}
	}

	return nil
}

// CanUserSendMessage checks if a user can send messages in a room
func (s *MessageService) CanUserSendMessage(ctx context.Context, userID, roomID string) (bool, error) {
	// Get room
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return false, fmt.Errorf("room not found: %w", err)
	}

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		return false, nil
	}

	// If room is muted, only moderators can send messages
	if room.IsMuted && !room.CanModerate(userID) {
		return false, nil
	}

	return true, nil
}

// GetMessageStats returns statistics about messages in a room
func (s *MessageService) GetMessageStats(ctx context.Context, roomID string) (map[string]interface{}, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// Get all messages for the room (we'll use a large limit to get all)
	messages, err := s.messageRepo.GetByRoomID(ctx, roomID, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages for stats: %w", err)
	}

	// Calculate statistics
	totalMessages := len(messages)
	textMessages := 0
	systemMessages := 0
	senderCounts := make(map[string]int)

	for _, message := range messages {
		if message.IsTextMessage() {
			textMessages++
			if message.SenderID != "" {
				senderCounts[message.SenderID]++
			}
		} else if message.IsSystemMessage() {
			systemMessages++
		}
	}

	stats := map[string]interface{}{
		"room_id":         roomID,
		"total_messages":  totalMessages,
		"text_messages":   textMessages,
		"system_messages": systemMessages,
		"unique_senders":  len(senderCounts),
	}

	// Add first and last message timestamps if messages exist
	if len(messages) > 0 {
		stats["first_message"] = messages[0].Timestamp
		stats["last_message"] = messages[len(messages)-1].Timestamp
	}

	return stats, nil
}

// SearchMessages searches for messages containing specific text in a room
func (s *MessageService) SearchMessages(ctx context.Context, roomID, query string, limit int) ([]*domain.Message, error) {
	// Verify room exists
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	// For now, we'll implement a simple search by getting all messages and filtering
	// In a production system, you might want to use a search engine like Elasticsearch
	messages, err := s.messageRepo.GetByRoomID(ctx, roomID, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages for search: %w", err)
	}

	var matchingMessages []*domain.Message
	for _, message := range messages {
		// Simple case-insensitive substring search
		if len(matchingMessages) >= limit {
			break
		}

		// Convert to lowercase for case-insensitive search
		content := message.Content
		searchQuery := query

		// Simple contains check (in a real implementation, you'd use proper text search)
		if len(content) >= len(searchQuery) {
			found := false
			for i := 0; i <= len(content)-len(searchQuery); i++ {
				match := true
				for j := 0; j < len(searchQuery); j++ {
					if content[i+j] != searchQuery[j] &&
						content[i+j] != searchQuery[j]+32 && // simple case conversion
						content[i+j] != searchQuery[j]-32 {
						match = false
						break
					}
				}
				if match {
					found = true
					break
				}
			}
			if found {
				matchingMessages = append(matchingMessages, message)
			}
		}
	}

	return matchingMessages, nil
}

// BroadcastTypingIndicator broadcasts typing status to room participants
func (s *MessageService) BroadcastTypingIndicator(ctx context.Context, userID, roomID string, isTyping bool) error {
	// Verify room exists and user is participant
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	if !room.IsParticipant(userID) {
		return fmt.Errorf("user is not a participant in this room")
	}

	// Broadcast typing indicator
	if err := s.realtimeService.BroadcastTypingIndicator(ctx, roomID, userID, isTyping); err != nil {
		return fmt.Errorf("failed to broadcast typing indicator: %w", err)
	}

	return nil
}
