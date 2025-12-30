package websocket

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"chat-backend/internal/domain"
	"chat-backend/internal/service"
)

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Clients by user ID for quick lookup
	userClients map[string][]*Client

	// Clients by room ID for room-based messaging
	roomClients map[string]map[*Client]bool

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Inbound messages from the clients
	broadcast chan *Message

	// Services for business logic
	messageService *service.MessageService
	roomService    *service.RoomService
	userService    *service.UserService

	// Typing indicators with timeout management
	typingIndicators map[string]map[string]*time.Timer // roomID -> userID -> timer

	// Mutex for thread-safe operations
	mutex sync.RWMutex

	// Context for cancellation
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHub creates a new WebSocket hub
func NewHub(messageService *service.MessageService, roomService *service.RoomService, userService *service.UserService) *Hub {
	ctx, cancel := context.WithCancel(context.Background())

	return &Hub{
		clients:          make(map[*Client]bool),
		userClients:      make(map[string][]*Client),
		roomClients:      make(map[string]map[*Client]bool),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		broadcast:        make(chan *Message),
		messageService:   messageService,
		roomService:      roomService,
		userService:      userService,
		typingIndicators: make(map[string]map[string]*time.Timer),
		ctx:              ctx,
		cancel:           cancel,
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case <-h.ctx.Done():
			return

		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// Stop stops the hub
func (h *Hub) Stop() {
	h.cancel()
}

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	userID := client.GetUserID()
	var wasOffline bool
	var onlineMessage *Message

	// Critical section - minimize time holding the lock
	h.mutex.Lock()
	wasOffline = len(h.userClients[userID]) == 0

	// Add to clients map
	h.clients[client] = true

	// Add to user clients map
	h.userClients[userID] = append(h.userClients[userID], client)
	h.mutex.Unlock()

	// Set user online status if this is their first connection
	if wasOffline {
		go func() {
			if err := h.userService.SetOnlineStatus(context.Background(), userID, true); err != nil {
				log.Printf("Error setting user online status: %v", err)
			}
		}()

		// Prepare broadcast message (outside mutex)
		onlineMessage = &Message{
			Type: "user_status",
			Data: map[string]interface{}{
				"user_id":   userID,
				"username":  client.GetUsername(),
				"is_online": true,
			},
			UserID:    userID,
			Timestamp: time.Now(),
		}
	}

	// Send welcome message
	welcomeMessage := &Message{
		Type: "connection",
		Data: map[string]interface{}{
			"status":  "connected",
			"user_id": userID,
			"message": "Connected to chat server",
		},
		Timestamp: time.Now(),
	}
	client.SendMessage(welcomeMessage)

	// Broadcast user online status (outside mutex to avoid deadlock)
	if onlineMessage != nil {
		h.broadcast <- onlineMessage
	}

	log.Printf("Client registered: %s (%s)", client.GetUsername(), userID)
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	userID := client.GetUserID()
	var offlineMessage *Message
	var stopTypingMessages []*Message

	h.mutex.Lock()
	if _, ok := h.clients[client]; ok {
		// Clean up typing indicators for this user
		for roomID, roomTyping := range h.typingIndicators {
			if timer, exists := roomTyping[userID]; exists {
				timer.Stop()
				delete(roomTyping, userID)
				if len(roomTyping) == 0 {
					delete(h.typingIndicators, roomID)
				}

				// Prepare typing stopped message
				stopTypingMessage := &Message{
					Type: "typing_indicator",
					Data: map[string]interface{}{
						"user_id":   userID,
						"username":  client.GetUsername(),
						"is_typing": false,
					},
					RoomID:    roomID,
					UserID:    userID,
					Timestamp: time.Now(),
				}
				stopTypingMessages = append(stopTypingMessages, stopTypingMessage)
			}
		}

		// Remove from clients map
		delete(h.clients, client)

		// Remove from user clients map
		userClients := h.userClients[userID]
		for i, c := range userClients {
			if c == client {
				h.userClients[userID] = append(userClients[:i], userClients[i+1:]...)
				break
			}
		}

		// If no more clients for this user, prepare offline message
		if len(h.userClients[userID]) == 0 {
			delete(h.userClients, userID)
			go func() {
				if err := h.userService.SetOnlineStatus(context.Background(), userID, false); err != nil {
					log.Printf("Error setting user offline status: %v", err)
				}
			}()

			// Prepare broadcast user offline status
			offlineMessage = &Message{
				Type: "user_status",
				Data: map[string]interface{}{
					"user_id":   userID,
					"username":  client.GetUsername(),
					"is_online": false,
				},
				UserID:    userID,
				Timestamp: time.Now(),
			}
		}

		// Remove from all room clients
		for roomID, roomClients := range h.roomClients {
			if _, exists := roomClients[client]; exists {
				delete(roomClients, client)
				if len(roomClients) == 0 {
					delete(h.roomClients, roomID)
				}
			}
		}
	}
	h.mutex.Unlock()

	// Send typing stopped messages to room participants (outside mutex)
	for _, stopTypingMessage := range stopTypingMessages {
		h.mutex.RLock()
		if roomClients, exists := h.roomClients[stopTypingMessage.RoomID]; exists {
			for roomClient := range roomClients {
				if roomClient != client {
					roomClient.SendMessage(stopTypingMessage)
				}
			}
		}
		h.mutex.RUnlock()
	}

	// Broadcast user offline status (outside mutex to avoid deadlock)
	if offlineMessage != nil {
		h.broadcast <- offlineMessage
	}

	// Close the client
	client.Close()

	log.Printf("Client unregistered: %s (%s)", client.GetUsername(), userID)
}

// broadcastMessage broadcasts a message to relevant clients
func (h *Hub) broadcastMessage(message *Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	switch message.Type {
	case "room_message", "system_message":
		// Broadcast to all clients in the room
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				client.SendMessage(message)
			}
		}

	case "typing_indicator":
		// Broadcast typing indicator to room participants (except sender)
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				if client.GetUserID() != message.UserID {
					client.SendMessage(message)
				}
			}
		}

	case "user_status":
		// Broadcast user status to all connected clients
		for client := range h.clients {
			client.SendMessage(message)
		}

	case "user_joined_room", "user_left_room":
		// Broadcast room events to room participants (except the user who joined/left)
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				if client.GetUserID() != message.UserID {
					client.SendMessage(message)
				}
			}
		}

	case "room_update", "room_muted", "room_unmuted":
		// Broadcast room updates to room participants
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				client.SendMessage(message)
			}
		}

	case "user_kicked":
		// Broadcast user kicked to room participants (except the kicked user)
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				client.SendMessage(message)
			}
		}

	default:
		log.Printf("Unknown message type for broadcasting: %s", message.Type)
	}
}

// handleMessage handles incoming messages from clients
func (h *Hub) handleMessage(client *Client, message *Message) {
	ctx := context.Background()

	switch message.Type {
	case "join_room":
		h.handleJoinRoom(ctx, client, message)

	case "leave_room":
		h.handleLeaveRoom(ctx, client, message)

	case "send_message":
		h.handleSendMessage(ctx, client, message)

	case "typing_start":
		h.handleTypingIndicator(ctx, client, message, true)

	case "typing_stop":
		h.handleTypingIndicator(ctx, client, message, false)

	case "get_room_history":
		h.handleGetRoomHistory(ctx, client, message)

	case "get_online_users":
		h.handleGetOnlineUsers(ctx, client, message)

	case "get_user_rooms":
		h.handleGetUserRooms(ctx, client, message)

	case "create_room":
		h.handleCreateRoom(ctx, client, message)

	case "kick_user":
		h.handleKickUser(ctx, client, message)

	case "mute_room":
		h.handleMuteRoom(ctx, client, message)

	case "unmute_room":
		h.handleUnmuteRoom(ctx, client, message)

	case "ping":
		h.handlePing(client, message)

	default:
		log.Printf("Unknown message type from client %s: %s", client.GetUserID(), message.Type)
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Unknown message type: " + message.Type,
			},
			Timestamp: time.Now(),
		})
	}
}

// handleJoinRoom handles room join requests
func (h *Hub) handleJoinRoom(ctx context.Context, client *Client, message *Message) {
	roomID, ok := message.Data.(map[string]interface{})["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid room_id",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Use RoomService to join the room (this handles business logic)
	userID := client.GetUserID()
	err := h.roomService.JoinRoom(ctx, roomID, userID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Get updated room information
	room, err := h.roomService.GetRoom(ctx, roomID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Failed to get room information",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Add client to room in WebSocket hub
	h.mutex.Lock()
	if h.roomClients[roomID] == nil {
		h.roomClients[roomID] = make(map[*Client]bool)
	}
	h.roomClients[roomID][client] = true
	h.mutex.Unlock()

	// Add room to client's subscriptions
	client.JoinRoom(roomID)

	// Send confirmation with room details
	client.SendMessage(&Message{
		Type: "room_joined",
		Data: map[string]interface{}{
			"room_id":           roomID,
			"room_name":         room.Name,
			"room_description":  room.Description,
			"participant_count": len(room.Participants),
			"is_muted":          room.IsMuted,
			"can_moderate":      room.CanModerate(userID),
			"message":           "Successfully joined room",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	})

	// Send system message about user joining (through MessageService)
	systemMessage := fmt.Sprintf("%s joined the room", client.GetUsername())
	_, err = h.messageService.SendSystemMessage(ctx, roomID, systemMessage)
	if err != nil {
		log.Printf("Failed to send join system message: %v", err)
	}

	log.Printf("Client %s joined room %s", userID, roomID)
}

// handleLeaveRoom handles room leave requests
func (h *Hub) handleLeaveRoom(ctx context.Context, client *Client, message *Message) {
	roomID, ok := message.Data.(map[string]interface{})["room_id"].(string)
	if !ok {
		return
	}

	userID := client.GetUserID()

	// Use RoomService to leave the room (this handles business logic)
	err := h.roomService.LeaveRoom(ctx, roomID, userID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Remove client from room in WebSocket hub
	h.mutex.Lock()
	if roomClients, exists := h.roomClients[roomID]; exists {
		delete(roomClients, client)
		if len(roomClients) == 0 {
			delete(h.roomClients, roomID)
		}
	}

	// Clean up typing indicators for this user in this room
	if roomTyping, exists := h.typingIndicators[roomID]; exists {
		if timer, exists := roomTyping[userID]; exists {
			timer.Stop()
			delete(roomTyping, userID)
			if len(roomTyping) == 0 {
				delete(h.typingIndicators, roomID)
			}
		}
	}
	h.mutex.Unlock()

	// Remove room from client's subscriptions
	client.LeaveRoom(roomID)

	// Send confirmation
	client.SendMessage(&Message{
		Type: "room_left",
		Data: map[string]interface{}{
			"room_id": roomID,
			"message": "Successfully left room",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	})

	// Send system message about user leaving (through MessageService)
	systemMessage := fmt.Sprintf("%s left the room", client.GetUsername())
	_, err = h.messageService.SendSystemMessage(ctx, roomID, systemMessage)
	if err != nil {
		log.Printf("Failed to send leave system message: %v", err)
	}

	log.Printf("Client %s left room %s", userID, roomID)
}

// handleSendMessage handles message sending
func (h *Hub) handleSendMessage(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid message data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	content, ok := data["content"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Message content is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Validate content length
	if len(content) == 0 {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Message content cannot be empty",
			},
			Timestamp: time.Now(),
		})
		return
	}

	if len(content) > 1000 {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Message content too long (max 1000 characters)",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Send message through message service for persistent storage
	sendMessageData := domain.SendMessageData{
		Content: content,
		RoomID:  roomID,
	}

	savedMessage, err := h.messageService.SendMessage(ctx, client.GetUserID(), sendMessageData)
	if err != nil {
		log.Printf("Error saving message: %v", err)
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Failed to send message: " + err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Get sender information for broadcasting
	sender, err := h.userService.GetProfile(ctx, client.GetUserID())
	if err != nil {
		log.Printf("Error getting sender info: %v", err)
		// Continue with basic info
	}

	// Broadcast the message to room participants
	broadcastMessage := &Message{
		Type: "room_message",
		Data: map[string]interface{}{
			"id":         savedMessage.ID,
			"content":    savedMessage.Content,
			"sender_id":  savedMessage.SenderID,
			"username":   client.GetUsername(),
			"created_at": savedMessage.Timestamp,
			"message_type": savedMessage.Type,
		},
		RoomID:    roomID,
		UserID:    client.GetUserID(),
		Timestamp: savedMessage.Timestamp,
	}

	// Add sender display name if available
	if sender != nil {
		broadcastMessage.Data.(map[string]interface{})["display_name"] = sender.Username
	}

	h.broadcast <- broadcastMessage

	log.Printf("Message sent from %s in room %s: %s", client.GetUserID(), roomID, content)
}

// handleTypingIndicator handles typing indicators
func (h *Hub) handleTypingIndicator(ctx context.Context, client *Client, message *Message, isTyping bool) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		return
	}

	userID := client.GetUserID()

	// Use MessageService to broadcast typing indicator (this handles business logic)
	err := h.messageService.BroadcastTypingIndicator(ctx, userID, roomID, isTyping)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	// Initialize room typing indicators if not exists
	if h.typingIndicators[roomID] == nil {
		h.typingIndicators[roomID] = make(map[string]*time.Timer)
	}

	// Cancel existing timer if any
	if timer, exists := h.typingIndicators[roomID][userID]; exists {
		timer.Stop()
		delete(h.typingIndicators[roomID], userID)
	}

	if isTyping {
		// Set typing indicator with 3-second timeout
		timer := time.AfterFunc(3*time.Second, func() {
			// Auto-stop typing after timeout
			h.mutex.Lock()
			if h.typingIndicators[roomID] != nil {
				delete(h.typingIndicators[roomID], userID)
				if len(h.typingIndicators[roomID]) == 0 {
					delete(h.typingIndicators, roomID)
				}
			}
			h.mutex.Unlock()

			// Broadcast typing stopped through MessageService
			err := h.messageService.BroadcastTypingIndicator(ctx, userID, roomID, false)
			if err != nil {
				log.Printf("Failed to broadcast typing stop: %v", err)
			}
		})

		h.typingIndicators[roomID][userID] = timer
	} else {
		// Clean up room if no more typing indicators
		if len(h.typingIndicators[roomID]) == 0 {
			delete(h.typingIndicators, roomID)
		}
	}

	// Broadcast typing indicator to WebSocket clients
	typingMessage := &Message{
		Type: "typing_indicator",
		Data: map[string]interface{}{
			"user_id":   userID,
			"username":  client.GetUsername(),
			"is_typing": isTyping,
		},
		RoomID:    roomID,
		UserID:    userID,
		Timestamp: time.Now(),
	}

	h.broadcast <- typingMessage
}

// handlePing handles ping messages
func (h *Hub) handlePing(client *Client, message *Message) {
	client.SendMessage(&Message{
		Type: "pong",
		Data: map[string]interface{}{
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	})
}

// BroadcastToRoom broadcasts a message to all clients in a room
func (h *Hub) BroadcastToRoom(roomID string, message *Message) {
	message.RoomID = roomID
	h.broadcast <- message
}

// BroadcastToUser broadcasts a message to all clients of a specific user
func (h *Hub) BroadcastToUser(userID string, message *Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clients, exists := h.userClients[userID]; exists {
		for _, client := range clients {
			client.SendMessage(message)
		}
	}
}

// GetOnlineUsers returns a list of online user IDs
func (h *Hub) GetOnlineUsers() []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	users := make([]string, 0, len(h.userClients))
	for userID := range h.userClients {
		users = append(users, userID)
	}
	return users
}

// GetRoomClients returns the number of clients in a room
func (h *Hub) GetRoomClients(roomID string) int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if roomClients, exists := h.roomClients[roomID]; exists {
		return len(roomClients)
	}
	return 0
}

// IsUserOnline checks if a user is online
func (h *Hub) IsUserOnline(userID string) bool {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	_, exists := h.userClients[userID]
	return exists
}

// RegisterClient registers a new client with the hub
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client from the hub
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}
// handleGetRoomHistory handles room history requests
func (h *Hub) handleGetRoomHistory(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid request data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Get limit from request, default to 50
	limit := 50
	if limitFloat, ok := data["limit"].(float64); ok {
		limit = int(limitFloat)
	}

	// Check if user can access this room
	room, err := h.roomService.GetRoom(ctx, roomID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room not found",
			},
			Timestamp: time.Now(),
		})
		return
	}

	if !room.IsParticipant(client.GetUserID()) {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "You are not a participant in this room",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Get room history
	messages, err := h.messageService.GetRecentRoomMessages(ctx, roomID, limit)
	if err != nil {
		log.Printf("Error getting room history: %v", err)
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Failed to get room history",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Convert messages to response format
	messageData := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		messageData[i] = map[string]interface{}{
			"id":           msg.ID,
			"content":      msg.Content,
			"sender_id":    msg.SenderID,
			"room_id":      msg.RoomID,
			"message_type": msg.Type,
			"created_at":   msg.Timestamp,
		}
	}

	// Send room history response
	client.SendMessage(&Message{
		Type: "room_history",
		Data: map[string]interface{}{
			"room_id":  roomID,
			"messages": messageData,
			"count":    len(messages),
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	})
}

// handleGetOnlineUsers handles online users requests
func (h *Hub) handleGetOnlineUsers(ctx context.Context, client *Client, message *Message) {
	onlineUsers := h.GetOnlineUsers()
	
	client.SendMessage(&Message{
		Type: "online_users",
		Data: map[string]interface{}{
			"users": onlineUsers,
			"count": len(onlineUsers),
		},
		Timestamp: time.Now(),
	})
}

// BroadcastSystemMessage broadcasts a system message to a room
func (h *Hub) BroadcastSystemMessage(roomID, content string) {
	systemMessage := &Message{
		Type: "system_message",
		Data: map[string]interface{}{
			"content": content,
			"room_id": roomID,
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	}

	h.broadcast <- systemMessage
}

// BroadcastUserJoined broadcasts when a user joins a room
func (h *Hub) BroadcastUserJoined(roomID, userID, username string) {
	joinMessage := &Message{
		Type: "user_joined_room",
		Data: map[string]interface{}{
			"user_id":  userID,
			"username": username,
			"room_id":  roomID,
		},
		RoomID:    roomID,
		UserID:    userID,
		Timestamp: time.Now(),
	}

	h.broadcast <- joinMessage
}

// BroadcastUserLeft broadcasts when a user leaves a room
func (h *Hub) BroadcastUserLeft(roomID, userID, username string) {
	leftMessage := &Message{
		Type: "user_left_room",
		Data: map[string]interface{}{
			"user_id":  userID,
			"username": username,
			"room_id":  roomID,
		},
		RoomID:    roomID,
		UserID:    userID,
		Timestamp: time.Now(),
	}

	h.broadcast <- leftMessage
}

// GetTypingUsers returns users currently typing in a room
func (h *Hub) GetTypingUsers(roomID string) []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	var typingUsers []string
	if roomTyping, exists := h.typingIndicators[roomID]; exists {
		for userID := range roomTyping {
			typingUsers = append(typingUsers, userID)
		}
	}

	return typingUsers
}
// handleGetUserRooms handles user rooms requests
func (h *Hub) handleGetUserRooms(ctx context.Context, client *Client, message *Message) {
	userID := client.GetUserID()
	
	rooms, err := h.roomService.GetUserRooms(ctx, userID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Failed to get user rooms",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Convert rooms to response format
	roomData := make([]map[string]interface{}, len(rooms))
	for i, room := range rooms {
		roomData[i] = map[string]interface{}{
			"id":               room.ID,
			"name":             room.Name,
			"description":      room.Description,
			"participant_count": len(room.Participants),
			"is_muted":         room.IsMuted,
			"can_moderate":     room.CanModerate(userID),
			"created_at":       room.CreatedAt,
		}
	}

	client.SendMessage(&Message{
		Type: "user_rooms",
		Data: map[string]interface{}{
			"rooms": roomData,
			"count": len(rooms),
		},
		Timestamp: time.Now(),
	})
}

// handleCreateRoom handles room creation requests
func (h *Hub) handleCreateRoom(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid request data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	name, ok := data["name"].(string)
	if !ok || len(name) == 0 {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room name is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	description, _ := data["description"].(string)

	roomData := domain.CreateRoomData{
		Name:        name,
		Description: description,
	}

	room, err := h.roomService.CreateRoom(ctx, client.GetUserID(), roomData)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	client.SendMessage(&Message{
		Type: "room_created",
		Data: map[string]interface{}{
			"room": map[string]interface{}{
				"id":               room.ID,
				"name":             room.Name,
				"description":      room.Description,
				"participant_count": len(room.Participants),
				"is_muted":         room.IsMuted,
				"can_moderate":     room.CanModerate(client.GetUserID()),
				"created_at":       room.CreatedAt,
			},
			"message": "Room created successfully",
		},
		Timestamp: time.Now(),
	})
}

// handleKickUser handles user kick requests
func (h *Hub) handleKickUser(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid request data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	targetUserID, ok := data["user_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "User ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	err := h.roomService.KickUser(ctx, roomID, client.GetUserID(), targetUserID)
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Remove kicked user from WebSocket room
	h.mutex.Lock()
	if roomClients, exists := h.roomClients[roomID]; exists {
		for roomClient := range roomClients {
			if roomClient.GetUserID() == targetUserID {
				delete(roomClients, roomClient)
				roomClient.LeaveRoom(roomID)
				
				// Notify kicked user
				roomClient.SendMessage(&Message{
					Type: "kicked_from_room",
					Data: map[string]interface{}{
						"room_id":      roomID,
						"kicked_by":    client.GetUserID(),
						"message":      "You have been kicked from the room",
					},
					RoomID:    roomID,
					Timestamp: time.Now(),
				})
				break
			}
		}
	}
	h.mutex.Unlock()

	client.SendMessage(&Message{
		Type: "user_kicked",
		Data: map[string]interface{}{
			"room_id":      roomID,
			"kicked_user":  targetUserID,
			"message":      "User kicked successfully",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	})
}

// handleMuteRoom handles room mute requests
func (h *Hub) handleMuteRoom(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid request data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	err := h.roomService.MuteRoom(ctx, roomID, client.GetUserID())
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Broadcast room muted to all participants
	muteMessage := &Message{
		Type: "room_muted",
		Data: map[string]interface{}{
			"room_id":      roomID,
			"muted_by":     client.GetUserID(),
			"is_muted":     true,
			"message":      "Room has been muted",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	}

	h.broadcast <- muteMessage
}

// handleUnmuteRoom handles room unmute requests
func (h *Hub) handleUnmuteRoom(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Invalid request data",
			},
			Timestamp: time.Now(),
		})
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "Room ID is required",
			},
			Timestamp: time.Now(),
		})
		return
	}

	err := h.roomService.UnmuteRoom(ctx, roomID, client.GetUserID())
	if err != nil {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Broadcast room unmuted to all participants
	unmuteMessage := &Message{
		Type: "room_unmuted",
		Data: map[string]interface{}{
			"room_id":      roomID,
			"unmuted_by":   client.GetUserID(),
			"is_muted":     false,
			"message":      "Room has been unmuted",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	}

	h.broadcast <- unmuteMessage
}