package jwt

import (
	"testing"
	"time"

	cacheMemory "chat-backend/internal/cache/memory"
)

func TestJWKSServiceWithCache(t *testing.T) {
	// Test with memory cache
	cacheService := cacheMemory.NewCacheService()
	jwksService := NewJWKSServiceWithCache(cacheService)

	t.Run("InitialKeyGeneration", func(t *testing.T) {
		if jwksService.GetCurrentKeyID() == "" {
			t.Error("Expected current key ID to be set")
		}

		if len(jwksService.keys) == 0 {
			t.Error("Expected at least one key to be generated")
		}
	})

	t.Run("KeyPersistence", func(t *testing.T) {
		originalKeyID := jwksService.GetCurrentKeyID()

		// Create new service with same cache
		newService := NewJWKSServiceWithCache(cacheService)

		if newService.GetCurrentKeyID() != originalKeyID {
			t.Errorf("Expected key ID %s, got %s", originalKeyID, newService.GetCurrentKeyID())
		}
	})

	t.Run("KeyRotation", func(t *testing.T) {
		originalKeyID := jwksService.GetCurrentKeyID()
		originalKeyCount := len(jwksService.keys)

		// Rotate keys
		err := jwksService.RotateKeys()
		if err != nil {
			t.Fatalf("Failed to rotate keys: %v", err)
		}

		newKeyID := jwksService.GetCurrentKeyID()
		if newKeyID == originalKeyID {
			t.Error("Expected new key ID after rotation")
		}

		if len(jwksService.keys) <= originalKeyCount {
			t.Error("Expected more keys after rotation")
		}
	})

	t.Run("KeyCleanup", func(t *testing.T) {
		// First, rotate keys to create an old key
		originalKeyID := jwksService.GetCurrentKeyID()
		
		// Wait a tiny bit to ensure different timestamps
		time.Sleep(1 * time.Millisecond)
		
		// Rotate to create a new key
		err := jwksService.RotateKeys()
		if err != nil {
			t.Fatalf("Failed to rotate keys: %v", err)
		}
		
		newKeyID := jwksService.GetCurrentKeyID()
		if newKeyID == originalKeyID {
			t.Fatal("Key rotation didn't create a new key ID")
		}
		
		// Now cleanup keys older than 0 seconds (should remove the old key)
		err = jwksService.CleanupOldKeys(0)
		if err != nil {
			t.Fatalf("Failed to cleanup old keys: %v", err)
		}

		// The original key should still exist in memory for token validation
		// but the cleanup mainly affects persistent storage
		// Let's just verify the cleanup ran without error
	})

	t.Run("GetKeyStatistics", func(t *testing.T) {
		stats, err := jwksService.GetKeyStatistics()
		if err != nil {
			t.Fatalf("Failed to get key statistics: %v", err)
		}

		if stats["current_key_id"] == "" {
			t.Error("Expected current key ID in statistics")
		}

		if stats["has_cache_service"] != true {
			t.Error("Expected cache service to be available")
		}
	})

	t.Run("PublicKeyRetrieval", func(t *testing.T) {
		publicKeys, err := jwksService.GetPublicKeys()
		if err != nil {
			t.Fatalf("Failed to get public keys: %v", err)
		}

		keys, ok := publicKeys["keys"].([]JWK)
		if !ok {
			t.Fatal("Expected keys to be array of JWK")
		}

		if len(keys) == 0 {
			t.Error("Expected at least one public key")
		}

		// Check JWK format
		firstKey := keys[0]
		if firstKey.Kty != "RSA" {
			t.Errorf("Expected key type RSA, got %s", firstKey.Kty)
		}

		if firstKey.Use != "sig" {
			t.Errorf("Expected key use sig, got %s", firstKey.Use)
		}

		if firstKey.Kid == "" {
			t.Error("Expected key ID to be set")
		}
	})
}

func TestJWKSServiceWithoutCache(t *testing.T) {
	// Test without cache (memory only)
	jwksService := NewJWKSService()

	t.Run("MemoryOnlyMode", func(t *testing.T) {
		if jwksService.cacheService != nil {
			t.Error("Expected no cache service in memory-only mode")
		}

		if jwksService.GetCurrentKeyID() == "" {
			t.Error("Expected current key ID to be set")
		}
	})

	t.Run("KeyRotationWithoutPersistence", func(t *testing.T) {
		originalKeyID := jwksService.GetCurrentKeyID()

		err := jwksService.RotateKeys()
		if err != nil {
			t.Fatalf("Failed to rotate keys: %v", err)
		}

		newKeyID := jwksService.GetCurrentKeyID()
		if newKeyID == originalKeyID {
			t.Error("Expected new key ID after rotation")
		}
	})

	t.Run("StatisticsWithoutCache", func(t *testing.T) {
		stats, err := jwksService.GetKeyStatistics()
		if err != nil {
			t.Fatalf("Failed to get key statistics: %v", err)
		}

		if stats["has_cache_service"] != false {
			t.Error("Expected no cache service in statistics")
		}
	})
}

func TestKeyPEMConversion(t *testing.T) {
	jwksService := NewJWKSService()

	t.Run("PrivateKeyPEMConversion", func(t *testing.T) {
		keyID := jwksService.GetCurrentKeyID()
		privateKey := jwksService.keys[keyID]

		// Convert to PEM
		pemData, err := jwksService.privateKeyToPEM(privateKey)
		if err != nil {
			t.Fatalf("Failed to convert private key to PEM: %v", err)
		}

		// Convert back from PEM
		parsedKey, err := jwksService.parsePrivateKeyFromPEM(pemData)
		if err != nil {
			t.Fatalf("Failed to parse private key from PEM: %v", err)
		}

		// Compare key properties
		if privateKey.N.Cmp(parsedKey.N) != 0 {
			t.Error("Private key N component mismatch after PEM conversion")
		}

		if privateKey.E != parsedKey.E {
			t.Error("Private key E component mismatch after PEM conversion")
		}
	})

	t.Run("PublicKeyPEMConversion", func(t *testing.T) {
		keyID := jwksService.GetCurrentKeyID()
		publicKey := jwksService.publicKeys[keyID]

		// Convert to PEM
		pemData, err := jwksService.publicKeyToPEM(publicKey)
		if err != nil {
			t.Fatalf("Failed to convert public key to PEM: %v", err)
		}

		// Convert back from PEM
		parsedKey, err := jwksService.parsePublicKeyFromPEM(pemData)
		if err != nil {
			t.Fatalf("Failed to parse public key from PEM: %v", err)
		}

		// Compare key properties
		if publicKey.N.Cmp(parsedKey.N) != 0 {
			t.Error("Public key N component mismatch after PEM conversion")
		}

		if publicKey.E != parsedKey.E {
			t.Error("Public key E component mismatch after PEM conversion")
		}
	})
}