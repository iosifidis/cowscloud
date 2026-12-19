package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// SessionCookieName is the HttpOnly cookie name used for browser sessions.
	SessionCookieName = "cowscloud_session"
	// DefaultTokenTTL is the default lifetime of a signed session token.
	DefaultTokenTTL = 24 * time.Hour
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// ValidRoles lists all allowed RBAC roles from docs/ARCHITECTURE.md.
var ValidRoles = map[string]bool{
	"admin":  true,
	"farmer": true,
	"worker": true,
	"vet":    true,
}

// User represents an authenticated user without sensitive fields.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active,omitempty"`
}

// Claims holds the JWT payload claims.
type Claims struct {
	Sub      int64  `json:"sub"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

// TokenManager signs and verifies HMAC-SHA256 JWT tokens.
type TokenManager struct {
	secret []byte
}

// NewTokenManager creates a TokenManager from the provided secret or JWT_SECRET env var.
// If neither is set, it generates a random 32-byte secret with a startup warning.
func NewTokenManager(secret string) *TokenManager {
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
	}
	if secret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			log.Fatalf("failed to generate JWT secret: %v", err)
		}
		log.Printf("WARNING: JWT_SECRET not set. Generated ephemeral 32-byte signing secret for this process.")
		return &TokenManager{secret: buf}
	}
	return &TokenManager{secret: []byte(secret)}
}

var jwtHeaderB64 = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

// Sign creates a signed HS256 JWT for the given user and TTL.
func (tm *TokenManager) Sign(user User, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		Sub:      user.ID,
		Username: user.Username,
		Role:     user.Role,
		Iat:      now.Unix(),
		Exp:      now.Add(ttl).Unix(),
	}

	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshal claims: %w", err)
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := jwtHeaderB64 + "." + payloadB64

	sig := tm.computeHMAC(signingInput)
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// Verify validates the JWT signature and expiration, returning the decoded Claims.
func (tm *TokenManager) Verify(tokenStr string) (*Claims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}

	expectedSig := tm.computeHMAC(signingInput)
	if !hmac.Equal(sig, expectedSig) {
		return nil, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if claims.Sub <= 0 || claims.Exp <= time.Now().Unix() {
		return nil, ErrExpiredToken
	}

	return &claims, nil
}

func (tm *TokenManager) computeHMAC(input string) []byte {
	mac := hmac.New(sha256.New, tm.secret)
	_, _ = mac.Write([]byte(input))
	return mac.Sum(nil)
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword compares a bcrypt hash against a plaintext password.
func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
