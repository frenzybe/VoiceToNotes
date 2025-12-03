// Package auth provides utilities for token generation and management.
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenManager provides an interface for generating and validating tokens.
type TokenManager interface {
	GenerateAccessToken(userID string) (string, error)
	GenerateRefreshToken(userID string) (string, error)
	GenerateSecureRandomToken(length int64) (string, error) // Updated to int64
}

type tokenManager struct {
	jwtSecret       []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

// NewTokenManager creates a new instance of TokenManager.
func NewTokenManager(jwtSecret string, accessTokenTTL, refreshTokenTTL time.Duration) TokenManager {
	return &tokenManager{
		jwtSecret:       []byte(jwtSecret),
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
	}
}

// GenerateAccessToken generates a new JWT access token for a given user ID.
func (tm *tokenManager) GenerateAccessToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(tm.accessTokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tm.jwtSecret)
}

// GenerateRefreshToken generates a new JWT refresh token for a given user ID.
func (tm *tokenManager) GenerateRefreshToken(userID string) (string, error) {
	// For simplicity, we'll use a secure random token for refresh tokens,
	// but a JWT-based refresh token with specific claims could also be used.
	// This example uses a random string, which needs to be stored and validated against.
	// If you want JWT for refresh tokens, you'd define different claims and expiration.
	return tm.GenerateSecureRandomToken(tm.refreshTokenTTL.Nanoseconds()) // Using nanoseconds for length
}

// GenerateSecureRandomToken generates a new cryptographically secure random token of a specified length.
func (tm *tokenManager) GenerateSecureRandomToken(length int64) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
