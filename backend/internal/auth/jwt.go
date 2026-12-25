package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

func ConfigureJWTSecret(secret string) error {
	if len(secret) < 32 {
		return errors.New("JWT secret must contain at least 32 bytes")
	}
	jwtSecret = []byte(secret)
	return nil
}

type Claims struct {
	Username string `json:"username"`
	IsRoot   bool   `json:"is_root"`
	jwt.RegisteredClaims
}

// GenerateToken creates a JWT token for a user
func GenerateToken(username string, isRoot bool) (string, error) {
	if len(jwtSecret) == 0 {
		return "", errors.New("JWT secret is not configured")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Username: username,
		IsRoot:   isRoot,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})

	return token.SignedString(jwtSecret)
}

// VerifyToken verifies and parses a JWT token
func VerifyToken(tokenString string) (*Claims, error) {
	if len(jwtSecret) == 0 {
		return nil, errors.New("JWT secret is not configured")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(bcryptPasswordBytes(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func VerifyPassword(password, hash string) bool {
	if _, err := bcrypt.Cost([]byte(hash)); err == nil {
		return bcrypt.CompareHashAndPassword([]byte(hash), bcryptPasswordBytes(password)) == nil
	}

	if len(hash) != hex.EncodedLen(sha256.Size) {
		return false
	}
	storedHash, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	legacyHash := sha256.Sum256([]byte(password))
	return subtle.ConstantTimeCompare(legacyHash[:], storedHash) == 1
}

func NeedsPasswordRehash(hash string) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	return err != nil || cost < bcrypt.DefaultCost
}

func bcryptPasswordBytes(password string) []byte {
	if len(password) > 72 {
		// Pre-hash long passwords to avoid bcrypt's 72-byte input limit.
		hash := sha256.Sum256([]byte(password))
		return []byte(hex.EncodeToString(hash[:]))
	}
	return []byte(password)
}
