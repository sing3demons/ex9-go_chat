package mongodb

import (
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	SigningKeyCollection = "signing_keys"
)

type SigningKeyRepository struct {
	collection *mongo.Collection
	expiresAt  time.Duration
	algorithms []string
}

func NewSigningKeyRepository(db *Database) repository.ISigningKeyRepository {
	alg := []string{}
	for _, a := range domain.GetSupportedAlgorithms([]string{"RS256", "ES256"}) {
		alg = append(alg, string(a))
	}
	repo := &SigningKeyRepository{
		collection: db.GetCollection(SigningKeyCollection),
		expiresAt:  30 * 24 * time.Hour, // 30 days
		algorithms: alg,
	}

	indexes := []mongo.IndexModel{
		// kid unique
		{
			Keys: bson.D{{Key: "kid", Value: 1}},
			Options: options.Index().
				SetUnique(true).
				SetName("uniq_kid"),
		},

		// algorithm index
		{
			Keys: bson.D{{Key: "algorithm", Value: 1}},
			Options: options.Index().
				SetName("idx_algorithm"),
		},

		// active index
		{
			Keys: bson.D{{Key: "active", Value: 1}},
			Options: options.Index().
				SetName("idx_active"),
		},

		// compound: algorithm + active
		{
			Keys: bson.D{
				{Key: "algorithm", Value: 1},
				{Key: "active", Value: 1},
			},
			Options: options.Index().
				SetName("idx_algorithm_active"),
		},

		// unique: only one active key per algorithm
		{
			Keys: bson.D{
				{Key: "algorithm", Value: 1},
				{Key: "active", Value: 1},
			},
			Options: options.Index().
				SetUnique(true).
				SetPartialFilterExpression(
					bson.D{{Key: "active", Value: true}},
				).
				SetName("uniq_active_algorithm"),
		},

		// TTL: delete expired inactive keys
		{
			Keys: bson.D{{Key: "expiresAt", Value: 1}},
			Options: options.Index().
				SetExpireAfterSeconds(0).
				SetPartialFilterExpression(
					bson.D{{Key: "active", Value: false}},
				).
				SetName("ttl_expired_inactive"),
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := repo.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		panic("failed to create signing keys indexes: " + err.Error())
	}

	return repo
}

func (j *SigningKeyRepository) generateRS256KeyPair() (privatePEM string, publicPEM string, err error) {
	// 1. Generate RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}

	// 2. Encode private key (PKCS1)
	privateBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privatePEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateBytes,
	}))

	// 3. Encode public key
	publicBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}

	publicPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicBytes,
	}))

	return privatePEM, publicPEM, nil
}
func (j *SigningKeyRepository) generateES256KeyPair() (privatePEM string, publicPEM string, err error) {
	// 1. Generate ECDSA key (P-256)
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}

	// 2. Encode private key (PKCS8)
	privateBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return "", "", err
	}

	privatePEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateBytes,
	}))

	// 3. Encode public key
	publicBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}

	publicPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicBytes,
	}))

	return privatePEM, publicPEM, nil
}
func (j *SigningKeyRepository) generateKeyPair(alg string) (string, string, error) {
	switch alg {
	case "RS256":
		return j.generateRS256KeyPair()
	case "ES256":
		return j.generateES256KeyPair()
	default:
		return "", "", errors.New("unsupported algorithm")
	}
}
func (j *SigningKeyRepository) generateKID(alg string, publicKeyPEM string) string {
	hash := sha256.Sum256([]byte(publicKeyPEM))

	// short & jwt-friendly
	fingerprint := base64.RawURLEncoding.EncodeToString(hash[:8])

	return string(alg) + "-" + fingerprint
}

func (j *SigningKeyRepository) LoadActiveKeyByAlgorithm() ([]domain.SigningKey, error) {
	if len(j.algorithms) == 0 {
		return nil, errors.New("no algorithms specified")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	filter := bson.M{
		"algorithm": bson.M{"$in": j.algorithms},
		"active":    true,
	}

	cursor, err := j.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var keys []domain.SigningKey
	for cursor.Next(ctx) {
		key := domain.SigningKey{}
		if err := cursor.Decode(&key); err != nil {
			continue
		}
		keys = append(keys, key)
	}

	for _, alg := range j.algorithms {
		found := false
		for _, key := range keys {
			if string(key.Algorithm) == alg {
				found = true
				break
			}
		}
		if !found {
			// Generate new key pair
			privateKey, publicKey, err := j.generateKeyPair(alg)
			if err != nil {
				return nil, err
			}

			kid := j.generateKID(alg, publicKey)

			now := time.Now()
			expires := now.Add(j.expiresAt)
			newKey := domain.SigningKey{
				KID:        kid,
				Algorithm:  domain.JWTAlgorithm(alg),
				PrivateKey: privateKey,
				PublicKey:  publicKey,
				Active:     true,
				CreatedAt:  now,
				ExpiresAt:  &expires,
			}

			_, err = j.collection.InsertOne(ctx, newKey)
			if err != nil {
				return nil, err
			}

			keys = append(keys, newKey)
		}
	}

	return keys, nil
}

func (j *SigningKeyRepository) DeactivateKeyByKID(kid string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	filter := bson.M{"kid": kid, "active": true}
	update := bson.M{
		"$set": bson.M{
			"active":    false,
			"expiresAt": time.Now().Add(30 * 24 * time.Hour),
		},
	}

	result, err := j.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("no active key found with the given KID")
	}

	return nil
}

func (j *SigningKeyRepository) CleanupOldInactiveKeys(olderThan time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cutoff := time.Now().Add(-olderThan)

	filter := bson.M{
		"active":    false,
		"createdAt": bson.M{"$lt": cutoff},
	}

	_, err := j.collection.DeleteMany(ctx, filter)
	return err
}

func (j *SigningKeyRepository) Find() ([]domain.SigningKey, error) {
	return j.LoadActiveKeyByAlgorithm()
}
