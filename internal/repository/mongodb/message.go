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

type MessageRepository struct {
	collection *mongo.Collection
}

func NewMessageRepository(db *Database) repository.MessageRepository {
	return &MessageRepository{
		collection: db.GetCollection("messages"),
	}
}

func (r *MessageRepository) Create(ctx context.Context, message *domain.Message) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Generate ID if not provided
	if message.ID == "" {
		message.ID = primitive.NewObjectID().Hex()
	}

	// Set timestamp if not provided
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// Convert string IDs to ObjectIDs for MongoDB
	objectID, err := primitive.ObjectIDFromHex(message.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	var senderObjectID primitive.ObjectID
	if message.SenderID != "" {
		senderObjectID, err = primitive.ObjectIDFromHex(message.SenderID)
		if err != nil {
			return fmt.Errorf("invalid sender ID format: %w", err)
		}
	}

	roomObjectID, err := primitive.ObjectIDFromHex(message.RoomID)
	if err != nil {
		return fmt.Errorf("invalid room ID format: %w", err)
	}

	// Create MongoDB document
	doc := bson.M{
		"_id":       objectID,
		"content":   message.Content,
		"sender_id": senderObjectID,
		"room_id":   roomObjectID,
		"timestamp": message.Timestamp,
		"type":      message.Type,
	}

	_, err = r.collection.InsertOne(ctx, doc)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	return nil
}

func (r *MessageRepository) GetByID(ctx context.Context, id string) (*domain.Message, error) {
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
			return nil, fmt.Errorf("message not found")
		}
		return nil, fmt.Errorf("failed to get message by ID: %w", err)
	}

	// Convert MongoDB document to domain Message
	message := &domain.Message{
		ID:        result["_id"].(primitive.ObjectID).Hex(),
		Content:   result["content"].(string),
		RoomID:    result["room_id"].(primitive.ObjectID).Hex(),
		Timestamp: result["timestamp"].(primitive.DateTime).Time(),
		Type:      result["type"].(string),
	}

	// Handle sender ID (might be empty for system messages)
	if senderID, ok := result["sender_id"].(primitive.ObjectID); ok && !senderID.IsZero() {
		message.SenderID = senderID.Hex()
	}

	return message, nil
}

func (r *MessageRepository) GetByRoomID(ctx context.Context, roomID string, limit, offset int) ([]*domain.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	roomObjectID, err := primitive.ObjectIDFromHex(roomID)
	if err != nil {
		return nil, fmt.Errorf("invalid room ID format: %w", err)
	}

	filter := bson.M{"room_id": roomObjectID}

	// Sort by timestamp descending (newest first), then reverse for chronological order
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(limit)).
		SetSkip(int64(offset))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages by room ID: %w", err)
	}
	defer cursor.Close(ctx)

	var messages []*domain.Message
	for cursor.Next(ctx) {
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode message: %w", err)
		}

		// Convert MongoDB document to domain Message
		message := &domain.Message{
			ID:        result["_id"].(primitive.ObjectID).Hex(),
			Content:   result["content"].(string),
			RoomID:    result["room_id"].(primitive.ObjectID).Hex(),
			Timestamp: result["timestamp"].(primitive.DateTime).Time(),
			Type:      result["type"].(string),
		}

		// Handle sender ID (might be empty for system messages)
		if senderID, ok := result["sender_id"].(primitive.ObjectID); ok && !senderID.IsZero() {
			message.SenderID = senderID.Hex()
		}

		messages = append(messages, message)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (r *MessageRepository) GetRecentByRoomID(ctx context.Context, roomID string, limit int) ([]*domain.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	roomObjectID, err := primitive.ObjectIDFromHex(roomID)
	if err != nil {
		return nil, fmt.Errorf("invalid room ID format: %w", err)
	}

	filter := bson.M{"room_id": roomObjectID}

	// Sort by timestamp descending to get most recent messages
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent messages by room ID: %w", err)
	}
	defer cursor.Close(ctx)

	var messages []*domain.Message
	for cursor.Next(ctx) {
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode message: %w", err)
		}

		// Convert MongoDB document to domain Message
		message := &domain.Message{
			ID:        result["_id"].(primitive.ObjectID).Hex(),
			Content:   result["content"].(string),
			RoomID:    result["room_id"].(primitive.ObjectID).Hex(),
			Timestamp: result["timestamp"].(primitive.DateTime).Time(),
			Type:      result["type"].(string),
		}

		// Handle sender ID (might be empty for system messages)
		if senderID, ok := result["sender_id"].(primitive.ObjectID); ok && !senderID.IsZero() {
			message.SenderID = senderID.Hex()
		}

		messages = append(messages, message)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (r *MessageRepository) Update(ctx context.Context, message *domain.Message) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(message.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	var senderObjectID primitive.ObjectID
	if message.SenderID != "" {
		senderObjectID, err = primitive.ObjectIDFromHex(message.SenderID)
		if err != nil {
			return fmt.Errorf("invalid sender ID format: %w", err)
		}
	}

	roomObjectID, err := primitive.ObjectIDFromHex(message.RoomID)
	if err != nil {
		return fmt.Errorf("invalid room ID format: %w", err)
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{
		"$set": bson.M{
			"content":   message.Content,
			"sender_id": senderObjectID,
			"room_id":   roomObjectID,
			"timestamp": message.Timestamp,
			"type":      message.Type,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update message: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("message not found")
	}

	return nil
}

func (r *MessageRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("message not found")
	}

	return nil
}