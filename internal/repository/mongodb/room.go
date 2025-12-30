package mongodb

import (
	"context"
	"fmt"
	"time"

	"chat-backend/internal/domain"
	"chat-backend/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RoomRepository struct {
	collection *mongo.Collection
}

func NewRoomRepository(db *Database) repository.RoomRepository {
	repo := &RoomRepository{
		collection: db.GetCollection("rooms"),
	}
	
	// Create indexes for performance optimization
	repo.createIndexes()
	
	return repo
}

func (r *RoomRepository) Create(ctx context.Context, room *domain.Room) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Generate ID if not provided
	if room.ID == "" {
		room.ID = primitive.NewObjectID().Hex()
	}

	// Convert string ID to ObjectID for MongoDB
	objectID, err := primitive.ObjectIDFromHex(room.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	// Convert string IDs to ObjectIDs for participants
	var participants []bson.M
	for _, p := range room.Participants {
		userObjectID, err := primitive.ObjectIDFromHex(p.UserID)
		if err != nil {
			return fmt.Errorf("invalid participant user ID format: %w", err)
		}
		roomObjectID, err := primitive.ObjectIDFromHex(p.RoomID)
		if err != nil {
			return fmt.Errorf("invalid participant room ID format: %w", err)
		}

		participants = append(participants, bson.M{
			"user_id":   userObjectID,
			"room_id":   roomObjectID,
			"role":      p.Role,
			"joined_at": p.JoinedAt,
		})
	}
	
	// Ensure participants is always an array, never null
	if participants == nil {
		participants = []bson.M{}
	}

	// Convert CreatedBy to ObjectID
	createdByObjectID, err := primitive.ObjectIDFromHex(room.CreatedBy)
	if err != nil {
		return fmt.Errorf("invalid created_by ID format: %w", err)
	}

	// Create MongoDB document
	doc := bson.M{
		"_id":          objectID,
		"name":         room.Name,
		"description":  room.Description,
		"created_by":   createdByObjectID,
		"created_at":   room.CreatedAt,
		"is_muted":     room.IsMuted,
		"participants": participants,
	}

	_, err = r.collection.InsertOne(ctx, doc)
	if err != nil {
		return fmt.Errorf("failed to create room: %w", err)
	}

	return nil
}

func (r *RoomRepository) GetByID(ctx context.Context, id string) (*domain.Room, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %w", err)
	}

	var result bson.M
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("room not found")
		}
		return nil, fmt.Errorf("failed to get room by ID: %w", err)
	}

	// Convert MongoDB document to domain Room
	room := &domain.Room{
		ID:          result["_id"].(primitive.ObjectID).Hex(),
		Name:        result["name"].(string),
		Description: result["description"].(string),
		CreatedBy:   result["created_by"].(primitive.ObjectID).Hex(),
		CreatedAt:   result["created_at"].(primitive.DateTime).Time(),
		IsMuted:     result["is_muted"].(bool),
	}

	// Convert participants
	if participantsData, ok := result["participants"].(primitive.A); ok {
		for _, p := range participantsData {
			if participantMap, ok := p.(bson.M); ok {
				participant := domain.RoomParticipant{
					UserID:   participantMap["user_id"].(primitive.ObjectID).Hex(),
					RoomID:   participantMap["room_id"].(primitive.ObjectID).Hex(),
					Role:     participantMap["role"].(string),
					JoinedAt: participantMap["joined_at"].(primitive.DateTime).Time(),
				}
				room.Participants = append(room.Participants, participant)
			}
		}
	}

	return room, nil
}

func (r *RoomRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Room, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	// Find rooms where user is a participant
	filter := bson.M{
		"participants.user_id": userObjectID,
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
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}

		// Convert MongoDB document to domain Room
		room := &domain.Room{
			ID:          result["_id"].(primitive.ObjectID).Hex(),
			Name:        result["name"].(string),
			Description: result["description"].(string),
			CreatedBy:   result["created_by"].(primitive.ObjectID).Hex(),
			CreatedAt:   result["created_at"].(primitive.DateTime).Time(),
			IsMuted:     result["is_muted"].(bool),
		}

		// Convert participants
		if participantsData, ok := result["participants"].(primitive.A); ok {
			for _, p := range participantsData {
				if participantMap, ok := p.(bson.M); ok {
					participant := domain.RoomParticipant{
						UserID:   participantMap["user_id"].(primitive.ObjectID).Hex(),
						RoomID:   participantMap["room_id"].(primitive.ObjectID).Hex(),
						Role:     participantMap["role"].(string),
						JoinedAt: participantMap["joined_at"].(primitive.DateTime).Time(),
					}
					room.Participants = append(room.Participants, participant)
				}
			}
		}

		rooms = append(rooms, room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}

func (r *RoomRepository) Update(ctx context.Context, room *domain.Room) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(room.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	// Convert participants to MongoDB format
	var participants []bson.M
	for _, p := range room.Participants {
		userObjectID, err := primitive.ObjectIDFromHex(p.UserID)
		if err != nil {
			return fmt.Errorf("invalid participant user ID format: %w", err)
		}
		roomObjectID, err := primitive.ObjectIDFromHex(p.RoomID)
		if err != nil {
			return fmt.Errorf("invalid participant room ID format: %w", err)
		}

		participants = append(participants, bson.M{
			"user_id":   userObjectID,
			"room_id":   roomObjectID,
			"role":      p.Role,
			"joined_at": p.JoinedAt,
		})
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{
		"$set": bson.M{
			"name":         room.Name,
			"description":  room.Description,
			"is_muted":     room.IsMuted,
			"participants": participants,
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

func (r *RoomRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) AddParticipant(ctx context.Context, roomID, userID string, role string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	roomObjectID, err := primitive.ObjectIDFromHex(roomID)
	if err != nil {
		return fmt.Errorf("invalid room ID format: %w", err)
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	// Check if user is already a participant
	filter := bson.M{
		"_id":                  roomObjectID,
		"participants.user_id": bson.M{"$ne": userObjectID},
	}

	participant := bson.M{
		"user_id":   userObjectID,
		"room_id":   roomObjectID,
		"role":      role,
		"joined_at": time.Now(),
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

func (r *RoomRepository) RemoveParticipant(ctx context.Context, roomID, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	roomObjectID, err := primitive.ObjectIDFromHex(roomID)
	if err != nil {
		return fmt.Errorf("invalid room ID format: %w", err)
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	filter := bson.M{"_id": roomObjectID}
	update := bson.M{
		"$pull": bson.M{
			"participants": bson.M{"user_id": userObjectID},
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
// createIndexes creates database indexes for performance optimization
func (r *RoomRepository) createIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Index for created_by queries
	createdByIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "created_by", Value: 1}},
	}

	// Index for participants.user_id queries (for finding user's rooms)
	participantsIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "participants.user_id", Value: 1}},
	}

	// Index for created_at (for sorting)
	createdAtIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}},
	}

	// Index for room name (for searching)
	nameIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "name", Value: 1}},
	}

	// Compound index for user rooms with sorting
	userRoomsIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "participants.user_id", Value: 1},
			{Key: "created_at", Value: -1},
		},
	}

	indexes := []mongo.IndexModel{
		createdByIndex,
		participantsIndex,
		createdAtIndex,
		nameIndex,
		userRoomsIndex,
	}

	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		fmt.Printf("Warning: failed to create room indexes: %v\n", err)
	}
}