package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Room struct {
	ID           primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name         string               `bson:"name" json:"name" validate:"required,min=1,max=100"`
	Description  string               `bson:"description,omitempty" json:"description,omitempty" validate:"max=500"`
	CreatedBy    primitive.ObjectID   `bson:"created_by" json:"createdBy"`
	CreatedAt    time.Time            `bson:"created_at" json:"createdAt"`
	IsMuted      bool                 `bson:"is_muted" json:"isMuted"`
	Participants []RoomParticipant    `bson:"participants" json:"participants"`
}

type RoomParticipant struct {
	UserID   primitive.ObjectID `bson:"user_id" json:"userId"`
	RoomID   primitive.ObjectID `bson:"room_id" json:"roomId"`
	Role     string             `bson:"role" json:"role"` // "member" | "moderator"
	JoinedAt time.Time          `bson:"joined_at" json:"joinedAt"`
}

type CreateRoomData struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description,omitempty" validate:"max=500"`
}

// Business logic methods
func (r *Room) AddParticipant(userID primitive.ObjectID, role string) {
	participant := RoomParticipant{
		UserID:   userID,
		RoomID:   r.ID,
		Role:     role,
		JoinedAt: time.Now(),
	}
	r.Participants = append(r.Participants, participant)
}

func (r *Room) RemoveParticipant(userID primitive.ObjectID) {
	for i, participant := range r.Participants {
		if participant.UserID == userID {
			r.Participants = append(r.Participants[:i], r.Participants[i+1:]...)
			break
		}
	}
}

func (r *Room) IsParticipant(userID primitive.ObjectID) bool {
	for _, participant := range r.Participants {
		if participant.UserID == userID {
			return true
		}
	}
	return false
}

func (r *Room) IsModerator(userID primitive.ObjectID) bool {
	for _, participant := range r.Participants {
		if participant.UserID == userID && participant.Role == "moderator" {
			return true
		}
	}
	return false
}

func (r *Room) IsCreator(userID primitive.ObjectID) bool {
	return r.CreatedBy == userID
}

func (r *Room) CanModerate(userID primitive.ObjectID) bool {
	return r.IsCreator(userID) || r.IsModerator(userID)
}

func NewRoom(data CreateRoomData, creatorID primitive.ObjectID) *Room {
	now := time.Now()
	room := &Room{
		Name:        data.Name,
		Description: data.Description,
		CreatedBy:   creatorID,
		CreatedAt:   now,
		IsMuted:     false,
		Participants: []RoomParticipant{},
	}
	
	// Add creator as moderator
	room.AddParticipant(creatorID, "moderator")
	
	return room
}