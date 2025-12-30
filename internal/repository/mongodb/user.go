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

type userMongoRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *Database) repository.UserRepository {
	repo := &userMongoRepository{
		collection: db.GetCollection("users"),
	}
	
	// Create indexes for performance optimization
	repo.createIndexes()
	
	return repo
}

func (r *userMongoRepository) Create(ctx context.Context, user *domain.User) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Generate ID if not provided
	if user.ID == "" {
		user.ID = primitive.NewObjectID().Hex()
	}

	// Convert string ID to ObjectID for MongoDB
	objectID, err := primitive.ObjectIDFromHex(user.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	// Create a MongoDB document with ObjectID
	doc := bson.M{
		"_id":           objectID,
		"username":      user.Username,
		"email":         user.Email,
		"password_hash": user.PasswordHash,
		"created_at":    user.CreatedAt,
		"last_seen":     user.LastSeen,
		"is_online":     user.IsOnline,
	}

	_, err = r.collection.InsertOne(ctx, doc)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("user with email or username already exists")
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userMongoRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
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
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	// Convert MongoDB document to domain User
	user := &domain.User{
		ID:           result["_id"].(primitive.ObjectID).Hex(),
		Username:     result["username"].(string),
		Email:        result["email"].(string),
		PasswordHash: result["password_hash"].(string),
		CreatedAt:    result["created_at"].(primitive.DateTime).Time(),
		LastSeen:     result["last_seen"].(primitive.DateTime).Time(),
		IsOnline:     result["is_online"].(bool),
	}

	return user, nil
}

func (r *userMongoRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var result bson.M
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	// Convert MongoDB document to domain User
	user := &domain.User{
		ID:           result["_id"].(primitive.ObjectID).Hex(),
		Username:     result["username"].(string),
		Email:        result["email"].(string),
		PasswordHash: result["password_hash"].(string),
		CreatedAt:    result["created_at"].(primitive.DateTime).Time(),
		LastSeen:     result["last_seen"].(primitive.DateTime).Time(),
		IsOnline:     result["is_online"].(bool),
	}

	return user, nil
}

func (r *userMongoRepository) Update(ctx context.Context, user *domain.User) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(user.ID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{
		"$set": bson.M{
			"username":      user.Username,
			"email":         user.Email,
			"password_hash": user.PasswordHash,
			"last_seen":     user.LastSeen,
			"is_online":     user.IsOnline,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *userMongoRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *userMongoRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var result bson.M
	err := r.collection.FindOne(ctx, bson.M{"username": username}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	// Convert MongoDB document to domain User
	user := &domain.User{
		ID:           result["_id"].(primitive.ObjectID).Hex(),
		Username:     result["username"].(string),
		Email:        result["email"].(string),
		PasswordHash: result["password_hash"].(string),
		CreatedAt:    result["created_at"].(primitive.DateTime).Time(),
		LastSeen:     result["last_seen"].(primitive.DateTime).Time(),
		IsOnline:     result["is_online"].(bool),
	}

	return user, nil
}

func (r *userMongoRepository) SetOnlineStatus(ctx context.Context, userID string, isOnline bool) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{
		"$set": bson.M{
			"is_online": isOnline,
			"last_seen": time.Now(),
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update user online status: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}
// createIndexes creates database indexes for performance optimization
func (r *userMongoRepository) createIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Index for email (unique)
	emailIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	// Index for username (unique)
	usernameIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	// Index for online status queries
	onlineIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "is_online", Value: 1}},
	}

	// Index for last_seen queries
	lastSeenIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "last_seen", Value: -1}},
	}

	// Compound index for online status and last seen
	compoundIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "is_online", Value: 1},
			{Key: "last_seen", Value: -1},
		},
	}

	indexes := []mongo.IndexModel{
		emailIndex,
		usernameIndex,
		onlineIndex,
		lastSeenIndex,
		compoundIndex,
	}

	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		fmt.Printf("Warning: failed to create user indexes: %v\n", err)
	}
}