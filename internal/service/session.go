package service

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
)

type SessionService struct {
	cacheService cache.CacheService
}

func NewSessionService(cacheService cache.CacheService) *SessionService {
	return &SessionService{
		cacheService: cacheService,
	}
}

// CreateSession creates a new user session
func (s *SessionService) CreateSession(ctx context.Context, userID, socketID string) (*domain.Session, error) {
	session := domain.NewSession(userID, socketID)
	
	// Store session in cache with 24 hour expiration
	sessionKey := fmt.Sprintf("session:%s", socketID)
	if err := s.cacheService.Set(sessionKey, session, 24*time.Hour); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Add user to online users set
	onlineUsersKey := "online_users"
	if err := s.cacheService.SAdd(onlineUsersKey, userID); err != nil {
		return nil, fmt.Errorf("failed to add user to online set: %w", err)
	}

	// Store user's socket ID for presence tracking
	userSocketKey := fmt.Sprintf("user_socket:%s", userID)
	if err := s.cacheService.Set(userSocketKey, socketID, 24*time.Hour); err != nil {
		return nil, fmt.Errorf("failed to store user socket: %w", err)
	}

	return session, nil
}

// GetSession retrieves a session by socket ID
func (s *SessionService) GetSession(ctx context.Context, socketID string) (*domain.Session, error) {
	sessionKey := fmt.Sprintf("session:%s", socketID)
	
	sessionData, err := s.cacheService.Get(sessionKey)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Type assertion to convert interface{} to *domain.Session
	session, ok := sessionData.(*domain.Session)
	if !ok {
		return nil, fmt.Errorf("invalid session data format")
	}

	return session, nil
}

// UpdateSessionActivity updates the last activity time for a session
func (s *SessionService) UpdateSessionActivity(ctx context.Context, socketID string) error {
	session, err := s.GetSession(ctx, socketID)
	if err != nil {
		return err
	}

	session.UpdateActivity()

	sessionKey := fmt.Sprintf("session:%s", socketID)
	if err := s.cacheService.Set(sessionKey, session, 24*time.Hour); err != nil {
		return fmt.Errorf("failed to update session activity: %w", err)
	}

	return nil
}

// JoinRoom adds a user to a room
func (s *SessionService) JoinRoom(ctx context.Context, socketID, roomID string) error {
	session, err := s.GetSession(ctx, socketID)
	if err != nil {
		return err
	}

	// Update session with room ID
	session.RoomID = &roomID
	session.UpdateActivity()

	sessionKey := fmt.Sprintf("session:%s", socketID)
	if err := s.cacheService.Set(sessionKey, session, 24*time.Hour); err != nil {
		return fmt.Errorf("failed to update session room: %w", err)
	}

	// Add user to room participants set
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	if err := s.cacheService.SAdd(roomParticipantsKey, session.UserID); err != nil {
		return fmt.Errorf("failed to add user to room participants: %w", err)
	}

	return nil
}

// LeaveRoom removes a user from a room
func (s *SessionService) LeaveRoom(ctx context.Context, socketID string) error {
	session, err := s.GetSession(ctx, socketID)
	if err != nil {
		return err
	}

	if session.RoomID != nil {
		// Remove user from room participants set
		roomParticipantsKey := fmt.Sprintf("room_participants:%s", *session.RoomID)
		if err := s.cacheService.SRem(roomParticipantsKey, session.UserID); err != nil {
			return fmt.Errorf("failed to remove user from room participants: %w", err)
		}

		// Clear room ID from session
		session.RoomID = nil
		session.UpdateActivity()

		sessionKey := fmt.Sprintf("session:%s", socketID)
		if err := s.cacheService.Set(sessionKey, session, 24*time.Hour); err != nil {
			return fmt.Errorf("failed to update session: %w", err)
		}
	}

	return nil
}

// DeleteSession removes a session and cleans up presence data
func (s *SessionService) DeleteSession(ctx context.Context, socketID string) error {
	session, err := s.GetSession(ctx, socketID)
	if err != nil {
		// Session might already be deleted, which is fine
		return nil
	}

	// Remove from room if in one
	if session.RoomID != nil {
		roomParticipantsKey := fmt.Sprintf("room_participants:%s", *session.RoomID)
		s.cacheService.SRem(roomParticipantsKey, session.UserID)
	}

	// Remove from online users set
	onlineUsersKey := "online_users"
	if err := s.cacheService.SRem(onlineUsersKey, session.UserID); err != nil {
		return fmt.Errorf("failed to remove user from online set: %w", err)
	}

	// Remove user's socket ID
	userSocketKey := fmt.Sprintf("user_socket:%s", session.UserID)
	if err := s.cacheService.Delete(userSocketKey); err != nil {
		return fmt.Errorf("failed to delete user socket: %w", err)
	}

	// Remove session
	sessionKey := fmt.Sprintf("session:%s", socketID)
	if err := s.cacheService.Delete(sessionKey); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

// GetOnlineUsers returns a list of online user IDs
func (s *SessionService) GetOnlineUsers(ctx context.Context) ([]string, error) {
	onlineUsersKey := "online_users"
	
	members, err := s.cacheService.SMembers(onlineUsersKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get online users: %w", err)
	}

	userIDs := make([]string, len(members))
	for i, member := range members {
		if userID, ok := member.(string); ok {
			userIDs[i] = userID
		}
	}

	return userIDs, nil
}

// GetRoomParticipants returns a list of user IDs in a room
func (s *SessionService) GetRoomParticipants(ctx context.Context, roomID string) ([]string, error) {
	roomParticipantsKey := fmt.Sprintf("room_participants:%s", roomID)
	
	members, err := s.cacheService.SMembers(roomParticipantsKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get room participants: %w", err)
	}

	userIDs := make([]string, len(members))
	for i, member := range members {
		if userID, ok := member.(string); ok {
			userIDs[i] = userID
		}
	}

	return userIDs, nil
}

// IsUserOnline checks if a user is currently online
func (s *SessionService) IsUserOnline(ctx context.Context, userID string) (bool, error) {
	onlineUsersKey := "online_users"
	return s.cacheService.SIsMember(onlineUsersKey, userID)
}

// GetUserSocketID returns the socket ID for a user if they're online
func (s *SessionService) GetUserSocketID(ctx context.Context, userID string) (string, error) {
	userSocketKey := fmt.Sprintf("user_socket:%s", userID)
	
	socketData, err := s.cacheService.Get(userSocketKey)
	if err != nil {
		return "", fmt.Errorf("user not online: %w", err)
	}

	socketID, ok := socketData.(string)
	if !ok {
		return "", fmt.Errorf("invalid socket ID format")
	}

	return socketID, nil
}