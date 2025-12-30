package mongodb

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RoomRepository struct {
	collection *mongo.Collection
}

func NewRoomRepository(db *Database) *RoomRepository {
	return &RoomRepository{
		collection: db.GetCollection("rooms"),
	}
}

func (r *RoomRepository) Create(room *domain.Room) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Set ID if not provided
	if room.ID == "" {
		room.ID = primitive.NewObjectID().Hex()
	}

	result, err := r.collection.InsertOne(ctx, room)
	if err != nil {
		return fmt.Errorf("failed to create room: %w", err)
	}

	// Update room ID if it was generated
	if insertedID, ok := result.InsertedID.(primitive.ObjectID); ok {
		room.ID = insertedID.Hex()
	}

	return nil
}

func (r *RoomRepository) GetByID(id primitive.ObjectID) (*domain.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var room domain.Room
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&room)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("room not found")
		}
		return nil, fmt.Errorf("failed to get room by ID: %w", err)
	}

	return &room, nil
}

func (r *RoomRepository) GetByUserID(userID primitive.ObjectID) ([]*domain.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Find rooms where user is a participant
	filter := bson.M{
		"participants.user_id": userID,
	}

	// Sort by created_at descending
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get rooms by user ID: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*domain.Room
	for cursor.Next(ctx) {
		var room domain.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}

func (r *RoomRepository) Update(room *domain.Room) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": room.ID}
	update := bson.M{
		"$set": bson.M{
			"name":         room.Name,
			"description":  room.Description,
			"is_muted":     room.IsMuted,
			"participants": room.Participants,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update room: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) AddParticipant(roomID, userID string, role string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check if user is already a participant
	filter := bson.M{
		"_id":                  roomID,
		"participants.user_id": bson.M{"$ne": userID},
	}

	participant := domain.RoomParticipant{
		UserID:   userID,
		RoomID:   roomID,
		Role:     role,
		JoinedAt: time.Now(),
	}

	update := bson.M{
		"$push": bson.M{
			"participants": participant,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to add participant: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found or user already a participant")
	}

	return nil
}

func (r *RoomRepository) RemoveParticipant(roomID, userID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$pull": bson.M{
			"participants": bson.M{"user_id": userID},
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to remove participant: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) SetMuteStatus(roomID primitive.ObjectID, isMuted bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$set": bson.M{
			"is_muted": isMuted,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to set room mute status: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) GetPublicRooms(limit int) ([]*domain.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// For now, return all rooms sorted by creation date
	// In the future, you might want to add a "public" field to rooms
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get public rooms: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*domain.Room
	for cursor.Next(ctx) {
		var room domain.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}
