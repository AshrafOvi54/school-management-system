package config

import (
	"fmt"
	"log"
	"os"
	"strings"
)

<<<<<<< HEAD
// Config অ্যাপ্লিকেশনের সব এনভায়রনমেন্ট কনফিগারেশন একসাথে ধরে রাখে
=======
// Config contains the settings the app reads from its environment.
>>>>>>> origin/main
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	ResultSecretKey string
	AppURL          string
	AllowedOrigins  []string
}

<<<<<<< HEAD
// AppConfig গ্লোবাল কনফিগারেশন ভেরিয়েবল (সার্ভার স্টার্টআপেই লোড ও ভ্যালিডেট হবে)
var AppConfig Config

// LoadConfig সার্ভার চালু হওয়ার সময় .env / সিস্টেম env থেকে সব ভেরিয়েবল লোড করে ও যাচাই করে।
// কোনো প্রয়োজনীয় সিক্রেট না থাকলে রিকোয়েস্টের সময় ক্র্যাশ না করে শুরুতেই পরিষ্কার এরর দেবে।
=======
// AppConfig holds the validated settings used throughout the app.
var AppConfig Config

// LoadConfig reads the environment and reports an error if required settings are missing.
>>>>>>> origin/main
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

<<<<<<< HEAD
	// ডিফল্ট লোকাল ফ্রন্টএন্ড অরিজিন + কাস্টম FRONTEND_URL (কমা দিয়ে একাধিক দেওয়া যাবে)
=======
	// Keep local development origins and add any configured frontend URLs.
>>>>>>> origin/main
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

<<<<<<< HEAD
	log.Println(" Configuration loaded & validated successfully!")
=======
	log.Println("Configuration loaded successfully.")
>>>>>>> origin/main
	return nil
}
