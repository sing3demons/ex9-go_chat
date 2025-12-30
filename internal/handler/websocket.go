package handler

import (
	"log"
	"net/http"

	"chat-backend/internal/service"
	"chat-backend/internal/websocket"

	"github.com/gin-gonic/gin"
)

type WebSocketHandler struct {
	hub         *websocket.Hub
	authService *service.AuthService
	userService *service.UserService
}

func NewWebSocketHandler(hub *websocket.Hub, authService *service.AuthService, userService *service.UserService) *WebSocketHandler {
	return &WebSocketHandler{
		hub:         hub,
		authService: authService,
		userService: userService,
	}
}

// HandleWebSocket handles WebSocket connection upgrades
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Get token from query parameter or header
	token := c.Query("token")
	if token == "" {
		// Try to get from Authorization header
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		}
	}

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication token required",
		})
		return
	}

	// Validate token and get user
	user, err := h.authService.ValidateToken(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired token",
		})
		return
	}

	// Check if user is already connected (prevent multiple connections)
	if h.hub.IsUserOnline(user.ID) {
		log.Printf("User %s already has an active WebSocket connection", user.ID)
		// Allow multiple connections but log it
	}

	// Update user's last seen and online status
	err = h.userService.SetOnlineStatus(c.Request.Context(), user.ID, true)
	if err != nil {
		log.Printf("Failed to set user online status: %v", err)
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := websocket.UpgradeConnection(c.Writer, c.Request)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		// Don't try to send JSON response after WebSocket upgrade attempt
		// The connection has already been hijacked
		return
	}

	// Create new client
	client := websocket.NewClient(h.hub, conn, user.ID, user.Username)

	// Register client with hub
	h.hub.RegisterClient(client)

	// Start client goroutines
	client.Run()

	log.Printf("WebSocket connection established for user %s (%s)", user.Username, user.ID)
}

// GetOnlineUsers returns currently online users
func (h *WebSocketHandler) GetOnlineUsers(c *gin.Context) {
	users := h.hub.GetOnlineUsers()
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

// GetRoomStats returns WebSocket statistics for a room
func (h *WebSocketHandler) GetRoomStats(c *gin.Context) {
	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Room ID is required",
		})
		return
	}

	clientCount := h.hub.GetRoomClients(roomID)
	c.JSON(http.StatusOK, gin.H{
		"room_id":      roomID,
		"active_clients": clientCount,
	})
}