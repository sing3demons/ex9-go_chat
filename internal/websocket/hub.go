package websocket

import (
	"context"
	"log"
	"sync"
	"time"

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
		clients:        make(map[*Client]bool),
		userClients:    make(map[string][]*Client),
		roomClients:    make(map[string]map[*Client]bool),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		broadcast:      make(chan *Message),
		messageService: messageService,
		roomService:    roomService,
		userService:    userService,
		ctx:            ctx,
		cancel:         cancel,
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
	h.mutex.Lock()
	defer h.mutex.Unlock()

	// Add to clients map
	h.clients[client] = true

	// Add to user clients map
	userID := client.GetUserID()
	h.userClients[userID] = append(h.userClients[userID], client)

	// Set user online status
	go func() {
		if err := h.userService.SetOnlineStatus(context.Background(), userID, true); err != nil {
			log.Printf("Error setting user online status: %v", err)
		}
	}()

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

	log.Printf("Client registered: %s (%s)", client.GetUsername(), userID)
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.clients[client]; ok {
		// Remove from clients map
		delete(h.clients, client)

		// Remove from user clients map
		userID := client.GetUserID()
		userClients := h.userClients[userID]
		for i, c := range userClients {
			if c == client {
				h.userClients[userID] = append(userClients[:i], userClients[i+1:]...)
				break
			}
		}

		// If no more clients for this user, set offline
		if len(h.userClients[userID]) == 0 {
			delete(h.userClients, userID)
			go func() {
				if err := h.userService.SetOnlineStatus(context.Background(), userID, false); err != nil {
					log.Printf("Error setting user offline status: %v", err)
				}
			}()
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

		// Close the client
		client.Close()

		log.Printf("Client unregistered: %s (%s)", client.GetUsername(), userID)
	}
}

// broadcastMessage broadcasts a message to relevant clients
func (h *Hub) broadcastMessage(message *Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	switch message.Type {
	case "room_message":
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
		// Broadcast user status to all clients
		for client := range h.clients {
			client.SendMessage(message)
		}

	case "room_update":
		// Broadcast room updates to room participants
		if roomClients, exists := h.roomClients[message.RoomID]; exists {
			for client := range roomClients {
				client.SendMessage(message)
			}
		}

	default:
		log.Printf("Unknown message type: %s", message.Type)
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

	case "ping":
		h.handlePing(client, message)

	default:
		log.Printf("Unknown message type from client %s: %s", client.GetUserID(), message.Type)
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

	// Check if user can join the room
	userID := client.GetUserID()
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

	// Check if user is a participant
	if !room.IsParticipant(userID) {
		client.SendMessage(&Message{
			Type: "error",
			Data: map[string]interface{}{
				"message": "You are not a participant in this room",
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Add client to room
	h.mutex.Lock()
	if h.roomClients[roomID] == nil {
		h.roomClients[roomID] = make(map[*Client]bool)
	}
	h.roomClients[roomID][client] = true
	h.mutex.Unlock()

	// Add room to client's subscriptions
	client.JoinRoom(roomID)

	// Send confirmation
	client.SendMessage(&Message{
		Type: "room_joined",
		Data: map[string]interface{}{
			"room_id": roomID,
			"message": "Successfully joined room",
		},
		RoomID:    roomID,
		Timestamp: time.Now(),
	})

	log.Printf("Client %s joined room %s", userID, roomID)
}

// handleLeaveRoom handles room leave requests
func (h *Hub) handleLeaveRoom(ctx context.Context, client *Client, message *Message) {
	roomID, ok := message.Data.(map[string]interface{})["room_id"].(string)
	if !ok {
		return
	}

	// Remove client from room
	h.mutex.Lock()
	if roomClients, exists := h.roomClients[roomID]; exists {
		delete(roomClients, client)
		if len(roomClients) == 0 {
			delete(h.roomClients, roomID)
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

	log.Printf("Client %s left room %s", client.GetUserID(), roomID)
}

// handleSendMessage handles message sending
func (h *Hub) handleSendMessage(ctx context.Context, client *Client, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		return
	}

	roomID, ok := data["room_id"].(string)
	if !ok {
		return
	}

	content, ok := data["content"].(string)
	if !ok {
		return
	}

	// Send message through message service
	// This would normally go through the HTTP API, but for WebSocket we'll call the service directly
	// In a real implementation, you might want to use a message queue or event system
	log.Printf("Message from %s in room %s: %s", client.GetUserID(), roomID, content)

	// Broadcast the message to room participants
	broadcastMessage := &Message{
		Type: "room_message",
		Data: map[string]interface{}{
			"content":   content,
			"sender_id": client.GetUserID(),
			"username":  client.GetUsername(),
		},
		RoomID:    roomID,
		UserID:    client.GetUserID(),
		Timestamp: time.Now(),
	}

	h.broadcast <- broadcastMessage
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

	// Broadcast typing indicator
	typingMessage := &Message{
		Type: "typing_indicator",
		Data: map[string]interface{}{
			"user_id":   client.GetUserID(),
			"username":  client.GetUsername(),
			"is_typing": isTyping,
		},
		RoomID:    roomID,
		UserID:    client.GetUserID(),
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
