package domain

import (
	"time"
)

type Message struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	Content   string    `bson:"content" json:"content" validate:"required,min=1,max=1000"`
	SenderID  string    `bson:"sender_id" json:"senderId"`
	RoomID    string    `bson:"room_id" json:"roomId"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	Type      string    `bson:"type" json:"type"` // "text" | "system"
}

type SendMessageData struct {
	Content string `json:"content" validate:"required,min=1,max=1000"`
	RoomID  string `json:"room_id" validate:"required"`
}

// Business logic methods
func (m *Message) IsSystemMessage() bool {
	return m.Type == "system"
}

func (m *Message) IsTextMessage() bool {
	return m.Type == "text"
}

func NewTextMessage(content string, senderID, roomID string) *Message {
	return &Message{
		Content:   content,
		SenderID:  senderID,
		RoomID:    roomID,
		Timestamp: time.Now(),
		Type:      "text",
	}
}

func NewSystemMessage(content string, roomID string) *Message {
	return &Message{
		Content:   content,
		SenderID:  "", // System messages have no sender
		RoomID:    roomID,
		Timestamp: time.Now(),
		Type:      "system",
	}
}