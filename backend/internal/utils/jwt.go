package utils

import (
	"errors"
	"os"
	"time"

	"school-management-backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims টোকেনের ভেতরে ইউজারের আইডি ও রোল সংরক্ষণ করে
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// getJWTSecret প্রথমে AppConfig থেকে, না থাকলে env থেকে সিক্রেট সংগ্রহ করে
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

// GenerateToken ২৪ ঘণ্টার মেয়াদের একটি সিকিউর HS256 JWT টোকেন তৈরি করে।
// রিকোয়েস্টের সময় log.Fatal না করে নিরাপদে error রিটার্ন করে।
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
