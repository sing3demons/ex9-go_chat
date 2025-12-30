package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"chat-backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type JWKSService struct {
	currentKeyID string
	keys         map[string]*rsa.PrivateKey
	publicKeys   map[string]*rsa.PublicKey
}

type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type JWKSet struct {
	Keys []JWK `json:"keys"`
}

func NewJWKSService() *JWKSService {
	service := &JWKSService{
		keys:       make(map[string]*rsa.PrivateKey),
		publicKeys: make(map[string]*rsa.PublicKey),
	}
	
	// Generate initial key pair
	service.generateKeyPair()
	
	return service
}

func (j *JWKSService) generateKeyPair() error {
	// Generate RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key: %w", err)
	}
	
	// Generate key ID
	keyID := fmt.Sprintf("key-%d", time.Now().Unix())
	
	// Store keys
	j.keys[keyID] = privateKey
	j.publicKeys[keyID] = &privateKey.PublicKey
	j.currentKeyID = keyID
	
	return nil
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
	// Generate new key pair
	if err := j.generateKeyPair(); err != nil {
		return fmt.Errorf("failed to rotate keys: %w", err)
	}
	
	// Keep old keys for a grace period (for token validation)
	// In production, you might want to clean up old keys after some time
	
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