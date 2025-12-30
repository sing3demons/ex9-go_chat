package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin for development
		// In production, you should validate the origin
		return true
	},
}

// UpgradeConnection upgrades an HTTP connection to WebSocket
func UpgradeConnection(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	return upgrader.Upgrade(w, r, nil)
}

// Client represents a WebSocket client connection
type Client struct {
	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// The hub that manages this client
	hub *Hub

	// User information
	userID   string
	username string

	// Rooms the client is subscribed to
	rooms map[string]bool
	mutex sync.RWMutex

	// Context for cancellation
	ctx    context.Context
	cancel context.CancelFunc
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	RoomID    string      `json:"room_id,omitempty"`
	UserID    string      `json:"user_id,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, userID, username string) *Client {
	ctx, cancel := context.WithCancel(context.Background())

	return &Client{
		conn:     conn,
		send:     make(chan []byte, 256),
		hub:      hub,
		userID:   userID,
		username: username,
		rooms:    make(map[string]bool),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// GetUserID returns the client's user ID
func (c *Client) GetUserID() string {
	return c.userID
}

// GetUsername returns the client's username
func (c *Client) GetUsername() string {
	return c.username
}

// IsInRoom checks if the client is subscribed to a room
func (c *Client) IsInRoom(roomID string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.rooms[roomID]
}

// JoinRoom subscribes the client to a room
func (c *Client) JoinRoom(roomID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.rooms[roomID] = true
}

// LeaveRoom unsubscribes the client from a room
func (c *Client) LeaveRoom(roomID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.rooms, roomID)
}

// GetRooms returns a list of rooms the client is subscribed to
func (c *Client) GetRooms() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	rooms := make([]string, 0, len(c.rooms))
	for roomID := range c.rooms {
		rooms = append(rooms, roomID)
	}
	return rooms
}

// SendMessage sends a message to the client
func (c *Client) SendMessage(message *Message) {
	select {
	case c.send <- c.encodeMessage(message):
	default:
		// Client's send channel is full, close the connection
		c.Close()
	}
}

// Close closes the client connection
func (c *Client) Close() {
	c.cancel()
	close(c.send)
}

// encodeMessage encodes a message to JSON bytes
func (c *Client) encodeMessage(message *Message) []byte {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error encoding message: %v", err)
		return []byte(`{"type":"error","data":"Failed to encode message"}`)
	}
	return data
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			_, messageBytes, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket error: %v", err)
				}
				return
			}

			// Parse the incoming message
			var message Message
			if err := json.Unmarshal(messageBytes, &message); err != nil {
				log.Printf("Error parsing message: %v", err)
				continue
			}

			// Set user information
			message.UserID = c.userID
			message.Timestamp = time.Now()

			// Handle the message
			c.hub.handleMessage(c, &message)
		}
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-c.ctx.Done():
			return
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Run starts the client's read and write pumps
func (c *Client) Run() {
	go c.writePump()
	go c.readPump()
}
