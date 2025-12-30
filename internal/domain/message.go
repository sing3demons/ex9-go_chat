package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Content   string             `bson:"content" json:"content" validate:"required,min=1,max=1000"`
	SenderID  primitive.ObjectID `bson:"sender_id" json:"senderId"`
	RoomID    primitive.ObjectID `bson:"room_id" json:"roomId"`
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
	Type      string             `bson:"type" json:"type"` // "text" | "system"
}

type SendMessageData struct {
	Content string             `json:"content" validate:"required,min=1,max=1000"`
	RoomID  primitive.ObjectID `json:"room_id" validate:"required"`
}

// Business logic methods
func (m *Message) IsSystemMessage() bool {
	return m.Type == "system"
}

func (m *Message) IsTextMessage() bool {
	return m.Type == "text"
}

func NewTextMessage(content string, senderID, roomID primitive.ObjectID) *Message {
	return &Message{
		Content:   content,
		SenderID:  senderID,
		RoomID:    roomID,
		Timestamp: time.Now(),
		Type:      "text",
	}
}

func NewSystemMessage(content string, roomID primitive.ObjectID) *Message {
	return &Message{
		Content:   content,
		SenderID:  primitive.NilObjectID, // System messages have no sender
		RoomID:    roomID,
		Timestamp: time.Now(),
		Type:      "system",
	}
}