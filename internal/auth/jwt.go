package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"course-selection-platform/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenTTL     = 15 * time.Minute
	RefreshSessionTTL  = 24 * time.Hour
	RefreshRememberTTL = 30 * 24 * time.Hour
)

func RefreshTokenTTL(rememberMe bool) time.Duration {
	if rememberMe {
		return RefreshRememberTTL
	}
	return RefreshSessionTTL
}

func GenerateToken(userData models.LoginToken, secret []byte) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   userData.ID,
		"email": userData.Email,
		"role":  userData.Role,
		"name":  userData.FirstName + " " + userData.LastName,
		"exp":   now.Add(AccessTokenTTL).Unix(),
		"iat":   now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func GenerateRefreshToken() (raw string, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	hash = HashRefreshToken(raw)
	return raw, hash, nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
