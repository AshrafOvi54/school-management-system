package utils

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"

	"school-management-backend/internal/config"
)

// CalculateGrade returns the letter grade and grade point for a score.
func CalculateGrade(marks float64) (string, float64) {
	switch {
	case marks >= 80:
		return "A+", 5.00
	case marks >= 70:
		return "A", 4.00
	case marks >= 60:
		return "A-", 3.50
	case marks >= 50:
		return "B", 3.00
	case marks >= 40:
		return "C", 2.00
	case marks >= 33:
		return "D", 1.00
	default:
		return "F", 0.00
	}
}

// getResultSecretKey returns the result-verification key from config or the environment.
func getResultSecretKey() (string, error) {
	if config.AppConfig.ResultSecretKey != "" {
		return config.AppConfig.ResultSecretKey, nil
	}
	secret := os.Getenv("RESULT_SECRET_KEY")
	if secret == "" {
		return "", errors.New("RESULT_SECRET_KEY is not configured")
	}
	return secret, nil
}

// GenerateVerificationHash creates a signed hash used to verify a student's result.
// It returns an error when the verification key is not configured.
func GenerateVerificationHash(studentID, examID uint, gpa float64) (string, error) {
	secretKey, err := getResultSecretKey()
	if err != nil {
		return "", err
	}
	data := fmt.Sprintf("STUDENT:%d_EXAM:%d_GPA:%.2f_SECRET:%s", studentID, examID, gpa, secretKey)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash), nil
}
