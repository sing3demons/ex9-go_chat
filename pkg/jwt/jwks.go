package jwt

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"time"

	"chat-backend/internal/cache"
	"chat-backend/internal/domain"
	"chat-backend/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

type JWKSService struct {
	currentKeyID         string
	keys                 map[string]*rsa.PrivateKey
	publicKeys           map[string]*rsa.PublicKey
	cacheService         cache.CacheService // เพิ่ม cache service สำหรับ persistent storage
	signingKeyRepository repository.ISigningKeyRepository
}

// StoredKey represents a key stored in persistent storage
type StoredKey struct {
	KeyID      string    `json:"key_id" bson:"key_id"`
	PrivateKey string    `json:"private_key" bson:"private_key"` // PEM encoded
	PublicKey  string    `json:"public_key" bson:"public_key"`   // PEM encoded
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
	IsActive   bool      `json:"is_active" bson:"is_active"`
}

type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use,omitempty"`
	Alg string `json:"alg,omitempty"`
	Kid string `json:"kid,omitempty"`

	// RSA
	N string `json:"n,omitempty"`
	E string `json:"e,omitempty"`

	// EC
	Crv string `json:"crv,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
}

type JWKSet struct {
	Keys []JWK `json:"keys"`
}

func NewJWKSServices(repo repository.ISigningKeyRepository, cacheService cache.CacheService) *JWKSService {
	svc := &JWKSService{
		signingKeyRepository: repo,
		keys:                 make(map[string]*rsa.PrivateKey),
		publicKeys:           make(map[string]*rsa.PublicKey),
		cacheService:         cacheService,
	}

	signingKeys, err := svc.signingKeyRepository.Find()
	if err != nil || len(signingKeys) == 0 {
		// No existing keys, generate new one
		svc.generateKeyPair()
	} else {
		// Load existing keys
		for _, sk := range signingKeys {
			privateKey, err := ParsePrivateKeyFromPEM(sk.PrivateKey)
			if err != nil {
				continue
			}
			publicKey, err := ParsePublicKeyFromPEM(sk.PublicKey)
			if err != nil {
				continue
			}

			rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
			if !ok {
				continue
			}
			rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
			if !ok {
				continue
			}

			svc.keys[sk.KID] = rsaPrivateKey
			svc.publicKeys[sk.KID] = rsaPublicKey

			// Set current key ID to the most recently created active key
			if sk.Active {
				if svc.currentKeyID == "" || sk.CreatedAt.After(sk.CreatedAt) {
					svc.currentKeyID = sk.KID
				}
			}

		}
	}
	return svc
}
func b64(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}
func RSAJWK(kid, alg string, pub *rsa.PublicKey) JWK {
	return JWK{
		Kty: "RSA",
		Use: "sig",
		Alg: string(alg),
		Kid: kid,
		N:   b64(pub.N.Bytes()),
		E:   b64(big.NewInt(int64(pub.E)).Bytes()),
	}
}
func ECJWK(kid, alg string, pub *ecdsa.PublicKey) JWK {
	return JWK{
		Kty: "EC",
		Use: "sig",
		Alg: string(alg),
		Kid: kid,
		Crv: "P-256",
		X:   b64(pub.X.Bytes()),
		Y:   b64(pub.Y.Bytes()),
	}
}

func ParsePrivateKeyFromPEM(pemData string) (any, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}

	switch block.Type {

	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(block.Bytes)

	case "EC PRIVATE KEY":
		return x509.ParseECPrivateKey(block.Bytes)

	case "PRIVATE KEY":
		return x509.ParsePKCS8PrivateKey(block.Bytes)

	default:
		return nil, fmt.Errorf("unsupported key type: %s", block.Type)
	}
}
func ParsePublicKeyFromPEM(pemData string) (any, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}

	return x509.ParsePKIXPublicKey(block.Bytes)
}

func NewJWKSService() *JWKSService {
	return NewJWKSServiceWithCache(nil)
}

func NewJWKSServiceWithCache(cacheService cache.CacheService) *JWKSService {
	service := &JWKSService{
		keys:         make(map[string]*rsa.PrivateKey),
		publicKeys:   make(map[string]*rsa.PublicKey),
		cacheService: cacheService,
	}

	// Load existing keys from storage หรือ generate ใหม่
	if err := service.loadOrGenerateKeys(); err != nil {
		// Fallback to memory-only mode
		service.generateKeyPair()
	}

	return service
}

func (j *JWKSService) loadOrGenerateKeys() error {
	if j.cacheService == nil {
		// No persistent storage, generate new key
		return j.generateKeyPair()
	}

	// Try to load current key ID
	currentKeyIDInterface, err := j.cacheService.Get("jwks:current_key_id")
	if err != nil || currentKeyIDInterface == nil {
		// No existing keys, generate new one
		return j.generateAndStoreKeyPair()
	}

	currentKeyID, ok := currentKeyIDInterface.(string)
	if !ok || currentKeyID == "" {
		// Invalid key ID, generate new one
		return j.generateAndStoreKeyPair()
	}

	// Load the current key
	if err := j.loadKeyFromStorage(currentKeyID); err != nil {
		// Failed to load, generate new one
		return j.generateAndStoreKeyPair()
	}

	// Load all available keys for validation
	if err := j.loadAllKeysFromStorage(); err != nil {
		// Continue with current key only
		return nil
	}

	j.currentKeyID = currentKeyID
	return nil
}

func (j *JWKSService) loadKeyFromStorage(keyID string) error {
	if j.cacheService == nil {
		return fmt.Errorf("no cache service available")
	}

	// Get stored key data
	keyDataInterface, err := j.cacheService.Get(fmt.Sprintf("jwks:key:%s", keyID))
	if err != nil {
		return fmt.Errorf("failed to load key %s: %w", keyID, err)
	}

	keyDataStr, ok := keyDataInterface.(string)
	if !ok {
		return fmt.Errorf("invalid key data format for key %s", keyID)
	}

	var storedKey StoredKey
	if err := json.Unmarshal([]byte(keyDataStr), &storedKey); err != nil {
		return fmt.Errorf("failed to unmarshal key data: %w", err)
	}

	// Parse private key
	privateKey, err := j.parsePrivateKeyFromPEM(storedKey.PrivateKey)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	// Parse public key
	publicKey, err := j.parsePublicKeyFromPEM(storedKey.PublicKey)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	// Store in memory
	j.keys[keyID] = privateKey
	j.publicKeys[keyID] = publicKey

	return nil
}

func (j *JWKSService) loadAllKeysFromStorage() error {
	if j.cacheService == nil {
		return fmt.Errorf("no cache service available")
	}

	// Get all key IDs
	keyIDsInterface, err := j.cacheService.SMembers("jwks:key_ids")
	if err != nil {
		return fmt.Errorf("failed to get key IDs: %w", err)
	}

	// Load each key
	for _, keyIDInterface := range keyIDsInterface {
		keyID, ok := keyIDInterface.(string)
		if !ok {
			continue
		}
		if keyID != j.currentKeyID { // Current key already loaded
			j.loadKeyFromStorage(keyID)
		}
	}

	return nil
}

func (j *JWKSService) generateAndStoreKeyPair() error {
	// Generate key pair
	if err := j.generateKeyPair(); err != nil {
		return err
	}

	// Store to persistent storage if available
	if j.cacheService != nil {
		return j.storeKeyPair(j.currentKeyID)
	}

	return nil
}
func (j *JWKSService) generateKeyPair() error {
	// Generate RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Generate unique key ID with nanoseconds for uniqueness
	keyID := fmt.Sprintf("key-%d", time.Now().UnixNano())

	// Store keys in memory
	j.keys[keyID] = privateKey
	j.publicKeys[keyID] = &privateKey.PublicKey
	j.currentKeyID = keyID

	return nil
}

func (j *JWKSService) storeKeyPair(keyID string) error {
	if j.cacheService == nil {
		return nil // No persistent storage
	}

	privateKey := j.keys[keyID]
	publicKey := j.publicKeys[keyID]

	// Convert keys to PEM format
	privateKeyPEM, err := j.privateKeyToPEM(privateKey)
	if err != nil {
		return fmt.Errorf("failed to convert private key to PEM: %w", err)
	}

	publicKeyPEM, err := j.publicKeyToPEM(publicKey)
	if err != nil {
		return fmt.Errorf("failed to convert public key to PEM: %w", err)
	}

	// Create stored key object
	storedKey := StoredKey{
		KeyID:      keyID,
		PrivateKey: privateKeyPEM,
		PublicKey:  publicKeyPEM,
		CreatedAt:  time.Now(),
		IsActive:   true,
	}

	// Serialize to JSON
	keyData, err := json.Marshal(storedKey)
	if err != nil {
		return fmt.Errorf("failed to marshal key data: %w", err)
	}

	// Store key data
	if err := j.cacheService.Set(fmt.Sprintf("jwks:key:%s", keyID), string(keyData), 0); err != nil {
		return fmt.Errorf("failed to store key: %w", err)
	}

	// Add to key IDs set
	if err := j.cacheService.SAdd("jwks:key_ids", keyID); err != nil {
		return fmt.Errorf("failed to add key ID to set: %w", err)
	}

	// Set as current key
	if err := j.cacheService.Set("jwks:current_key_id", keyID, 0); err != nil {
		return fmt.Errorf("failed to set current key ID: %w", err)
	}

	return nil
}

func (j *JWKSService) privateKeyToPEM(privateKey *rsa.PrivateKey) (string, error) {
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return "", err
	}

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	return string(privateKeyPEM), nil
}

func (j *JWKSService) publicKeyToPEM(publicKey *rsa.PublicKey) (string, error) {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return string(publicKeyPEM), nil
}

func (j *JWKSService) parsePrivateKeyFromPEM(pemData string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}

	return rsaPrivateKey, nil
}

func (j *JWKSService) parsePublicKeyFromPEM(pemData string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPublicKey, nil
}

func (j *JWKSService) GetPublicKeys() (map[string]interface{}, error) {
	jwks := JWKSet{
		Keys: make([]JWK, 0, len(j.publicKeys)),
	}

	for keyID, publicKey := range j.publicKeys {
		// Convert public key to JWK format
		n := base64.RawURLEncoding.EncodeToString(publicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(publicKey.E)).Bytes())

		jwk := JWK{
			Kty: "RSA",
			Use: "sig",
			Kid: keyID,
			N:   n,
			E:   e,
		}

		jwks.Keys = append(jwks.Keys, jwk)
	}

	// Convert to map for JSON response
	result := make(map[string]interface{})
	result["keys"] = jwks.Keys

	return result, nil
}

func (j *JWKSService) GetPrivateKey(keyID string) (interface{}, error) {
	if keyID == "" {
		keyID = j.currentKeyID
	}

	privateKey, exists := j.keys[keyID]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", keyID)
	}

	return privateKey, nil
}

func (j *JWKSService) GetCurrentKeyID() string {
	return j.currentKeyID
}

func (j *JWKSService) RotateKeys() error {
	// Generate new key pair with new key ID
	oldKeyID := j.currentKeyID
	if err := j.generateKeyPair(); err != nil {
		return fmt.Errorf("failed to rotate keys: %w", err)
	}

	// Store new key to persistent storage
	if j.cacheService != nil {
		if err := j.storeKeyPair(j.currentKeyID); err != nil {
			return fmt.Errorf("failed to store rotated key: %w", err)
		}
	}

	// Log the rotation
	if oldKeyID != j.currentKeyID {
		// Successfully rotated to new key
	}

	return nil
}

// CleanupOldKeys removes keys older than the specified duration
func (j *JWKSService) CleanupOldKeys(maxAge time.Duration) error {
	if j.cacheService == nil {
		return nil // No persistent storage
	}

	cutoffTime := time.Now().Add(-maxAge)

	// Get all key IDs
	keyIDsInterface, err := j.cacheService.SMembers("jwks:key_ids")
	if err != nil {
		return fmt.Errorf("failed to get key IDs: %w", err)
	}

	for _, keyIDInterface := range keyIDsInterface {
		keyID, ok := keyIDInterface.(string)
		if !ok {
			continue
		}

		if keyID == j.currentKeyID {
			continue // Don't delete current key
		}

		// Load key to check creation time
		keyDataInterface, err := j.cacheService.Get(fmt.Sprintf("jwks:key:%s", keyID))
		if err != nil {
			continue
		}

		keyDataStr, ok := keyDataInterface.(string)
		if !ok {
			continue
		}

		var storedKey StoredKey
		if err := json.Unmarshal([]byte(keyDataStr), &storedKey); err != nil {
			continue
		}

		// Delete if too old
		if storedKey.CreatedAt.Before(cutoffTime) {
			j.cacheService.Delete(fmt.Sprintf("jwks:key:%s", keyID))
			j.cacheService.SRem("jwks:key_ids", keyID)

			// Remove from memory
			delete(j.keys, keyID)
			delete(j.publicKeys, keyID)
		}
	}

	return nil
}

func (j *JWKSService) ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &domain.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Check signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// Get key ID from token header
		keyID, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("missing key ID in token header")
		}

		// Get public key for validation
		return j.GetPublicKeyForValidation(keyID)
	})

	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	return token, nil
}

func (j *JWKSService) GetPublicKeyForValidation(keyID string) (interface{}, error) {
	publicKey, exists := j.publicKeys[keyID]
	if !exists {
		return nil, fmt.Errorf("unknown key ID: %s", keyID)
	}

	return publicKey, nil
}

// GetKeyStatistics returns statistics about stored keys
func (j *JWKSService) GetKeyStatistics() (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"current_key_id":    j.currentKeyID,
		"total_keys":        len(j.keys),
		"memory_keys":       len(j.keys),
		"has_cache_service": j.cacheService != nil,
	}

	if j.cacheService != nil {
		// Get stored key count
		keyIDsInterface, err := j.cacheService.SMembers("jwks:key_ids")
		if err == nil {
			keyIDs := make([]string, 0)
			for _, keyIDInterface := range keyIDsInterface {
				if keyID, ok := keyIDInterface.(string); ok {
					keyIDs = append(keyIDs, keyID)
				}
			}
			stats["stored_keys"] = len(keyIDs)
			stats["stored_key_ids"] = keyIDs

			// Get key details
			keyDetails := make([]map[string]interface{}, 0)
			for _, keyID := range keyIDs {
				keyDataInterface, err := j.cacheService.Get(fmt.Sprintf("jwks:key:%s", keyID))
				if err == nil {
					if keyDataStr, ok := keyDataInterface.(string); ok {
						var storedKey StoredKey
						if json.Unmarshal([]byte(keyDataStr), &storedKey) == nil {
							keyDetails = append(keyDetails, map[string]interface{}{
								"key_id":     storedKey.KeyID,
								"created_at": storedKey.CreatedAt,
								"is_active":  storedKey.IsActive,
								"age_hours":  time.Since(storedKey.CreatedAt).Hours(),
							})
						}
					}
				}
			}
			stats["key_details"] = keyDetails
		}
	}

	return stats, nil
}
