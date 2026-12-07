package utils

import (
	"errors"
	"os"
	"time"

	"school-management-backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims contains the user details stored in a signed token.
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// getJWTSecret returns the signing key from the app config or environment.
func getJWTSecret() (string, error) {
	if config.AppConfig.JWTSecret != "" {
		return config.AppConfig.JWTSecret, nil
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET is not configured")
	}
	return secret, nil
}

// GenerateToken creates an HS256 token that expires after 24 hours.
// It returns an error when the signing key is not configured.
func GenerateToken(userID uint, role string) (string, error) {
	secretStr, err := getJWTSecret()
	if err != nil {
		return "", err
	}

	claims := JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretStr))
}
