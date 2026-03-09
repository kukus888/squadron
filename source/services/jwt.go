package services

import (
	"crypto/rand"
	"kukus888/squadron/v2/models"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTKeyProvider is a simple singleton to provide the JWT key for signing tokens.
type JWTKeyProvider struct {
	Key []byte
}

var lock = &sync.Once{}
var provider *JWTKeyProvider

// GetJWTKeyProvider returns the singleton instance of JWTKeyProvider.
// It generates a new key if it doesn't exist.
func GetJWTKeyProvider() *JWTKeyProvider {
	if provider == nil {
		lock.Do(func() {
			jwtKey := make([]byte, 384)
			rand.Read(jwtKey)
			provider = &JWTKeyProvider{
				Key: jwtKey,
			}
		})
	}
	return provider
}

// SetJWTKey allows setting a custom key for JWT signing.
// This is useful for testing or if you want to use a persistent key.
func SetJWTKey(key []byte) {
	lock.Do(func() {
		provider = &JWTKeyProvider{
			Key: key,
		}
	})
}

type Claims struct {
	Username string `json:"username"`
	UserID   uint64 `json:"user_id"`
	jwt.RegisteredClaims
}

// GenerateToken creates a JWT token for the given user with an expiration time of 1 hour.
func GenerateToken(user models.User) (string, error) {
	expirationTime := time.Now().Add(1 * time.Hour)
	claims := &Claims{
		Username: user.Username,
		UserID:   user.Id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(GetJWTKeyProvider().Key)
}

// RegenerateToken creates a new token with the same claims but a new expiration time.
func RegenerateToken(claims *Claims) (string, error) {
	expirationTime := time.Now().Add(1 * time.Hour)
	claims.ExpiresAt = jwt.NewNumericDate(expirationTime)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(GetJWTKeyProvider().Key)
}
