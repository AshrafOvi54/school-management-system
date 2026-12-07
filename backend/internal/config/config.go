package config

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// Config contains the settings the app reads from its environment.
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	ResultSecretKey string
	AppURL          string
	AllowedOrigins  []string
}

// AppConfig holds the validated settings used throughout the app.
var AppConfig Config

// LoadConfig reads the environment and reports an error if required settings are missing.
func LoadConfig() error {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL environment variable is missing")
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		return fmt.Errorf("JWT_SECRET environment variable is missing")
	}

	resultSecret := strings.TrimSpace(os.Getenv("RESULT_SECRET_KEY"))
	if resultSecret == "" {
		return fmt.Errorf("RESULT_SECRET_KEY environment variable is missing")
	}

	appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	if appURL == "" {
		appURL = "http://localhost:" + port
	}

	// Keep local development origins and add any configured frontend URLs.
	origins := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:4173",
	}
	if customOrigins := strings.TrimSpace(os.Getenv("FRONTEND_URL")); customOrigins != "" {
		for _, origin := range strings.Split(customOrigins, ",") {
			trimmed := strings.TrimRight(strings.TrimSpace(origin), "/")
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
	}

	AppConfig = Config{
		Port:            port,
		DatabaseURL:     dbURL,
		JWTSecret:       jwtSecret,
		ResultSecretKey: resultSecret,
		AppURL:          appURL,
		AllowedOrigins:  origins,
	}

	log.Println("Configuration loaded successfully.")
	return nil
}
