package service

import (
	"chat-backend/internal/cache"
	"chat-backend/internal/repository"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
)

type JWKSService struct {
	signingKeyRepository repository.ISigningKeyRepository
	cacheService         cache.CacheService
	algorithms           []string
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
		cacheService:         cacheService,
		algorithms:           []string{},
	}

	return svc
}
func (j *JWKSService) b64(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}
func (j *JWKSService) RSAJWK(kid, alg string, pub *rsa.PublicKey) JWK {
	return JWK{
		Kty: "RSA",
		Use: "sig",
		Alg: string(alg),
		Kid: kid,
		N:   j.b64(pub.N.Bytes()),
		E:   j.b64(big.NewInt(int64(pub.E)).Bytes()),
	}
}
func (j *JWKSService) ECJWK(kid, alg string, pub *ecdsa.PublicKey) JWK {
	return JWK{
		Kty: "EC",
		Use: "sig",
		Alg: string(alg),
		Kid: kid,
		Crv: "P-256",
		X:   j.b64(pub.X.Bytes()),
		Y:   j.b64(pub.Y.Bytes()),
	}
}

func (j *JWKSService) ParsePrivateKeyFromPEM(pemData string) (any, error) {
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
func (j *JWKSService) ParsePublicKeyFromPEM(pemData string) (any, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}

	return x509.ParsePKIXPublicKey(block.Bytes)
}

func (j *JWKSService) GetJWKS() (map[string][]JWK, error) {
	// load from cache
	jwks := JWKSet{
		Keys: []JWK{},
	}
	for _, alg := range j.algorithms {
		cacheKey := fmt.Sprintf("jwks_%s", alg)
		if cached, err := j.cacheService.Get(cacheKey); err == nil && cached != nil {
			if jwk, ok := cached.(JWK); ok {
				jwks.Keys = append(jwks.Keys, jwk)
				continue
			}
		}
	}
	if len(jwks.Keys) == len(j.algorithms) {
		result := map[string][]JWK{
			"keys": jwks.Keys,
		}
		return result, nil
	}

	// Load signing keys from repository
	signingKeys, err := j.signingKeyRepository.Find()
	if err != nil {
		return nil, err
	}

	for _, sk := range signingKeys {
		publicKey, err := j.ParsePublicKeyFromPEM(sk.PublicKey)
		if err != nil {
			continue
		}
		alg := string(sk.Algorithm)
		cacheKey := fmt.Sprintf("jwks_%s", alg)

		switch pk := publicKey.(type) {
		case *rsa.PublicKey:
			jwk := j.RSAJWK(sk.KID, string(sk.Algorithm), pk)
			jwks.Keys = append(jwks.Keys, jwk)
			j.cacheService.Set(cacheKey, jwk, 3600)
		case *ecdsa.PublicKey:
			jwk := j.ECJWK(sk.KID, string(sk.Algorithm), pk)
			jwks.Keys = append(jwks.Keys, jwk)
			j.cacheService.Set(cacheKey, jwk, 3600)
		default:
			continue
		}

		j.algorithms = append(j.algorithms, alg)

	}

	result := map[string][]JWK{
		"keys": jwks.Keys,
	}

	return result, nil

}
