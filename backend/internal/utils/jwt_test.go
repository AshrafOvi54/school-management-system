package utils

import (
	"testing"

	"school-management-backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	prev := config.AppConfig.JWTSecret
	config.AppConfig.JWTSecret = "test-jwt-secret"
	defer func() { config.AppConfig.JWTSecret = prev }()

	tokenStr, err := GenerateToken(42, "teacher")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-jwt-secret"), nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("generated token invalid: %v", err)
	}
	if claims.UserID != 42 || claims.Role != "teacher" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

<<<<<<< HEAD
	// JWT_SECRET না থাকলে error রিটার্ন করবে
=======
>>>>>>> origin/main
	config.AppConfig.JWTSecret = ""
	t.Setenv("JWT_SECRET", "")
	if _, err := GenerateToken(1, "admin"); err == nil {
		t.Fatal("expected error when JWT_SECRET is missing")
	}
}
