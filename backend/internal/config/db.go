package config

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// ConnectDB opens the PostgreSQL connection using the configured database URL.
func ConnectDB() {
	dsn := AppConfig.DatabaseURL
	if dsn == "" {
		log.Fatal("DATABASE_URL is not configured; call config.LoadConfig() first")
	}

	var err error
	DB, err = gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, // Required for compatibility with the Neon connection pooler.
	}), &gorm.Config{
		PrepareStmt: false,
		Logger:      logger.Default.LogMode(logger.Error), // Keep SQL logs focused on errors.
	})
	if err != nil {
		log.Fatal("Failed to connect to Cloud PostgreSQL: ", err)
	}

	// Keep the connection pool small for the serverless database.
	if sqlDB, poolErr := DB.DB(); poolErr == nil {
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	fmt.Println("Connected to Cloud PostgreSQL.")
}
