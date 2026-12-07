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

// ConnectDB Cloud PostgreSQL (Neon) ডাটাবেজের সাথে GORM কানেকশন স্থাপন করে।
// Neon-এর -pooler (PgBouncer) সাপোর্ট ও পরিষ্কার লগিংয়ের জন্য PreferSimpleProtocol ও logger.Error ব্যবহার করা হয়েছে।
func ConnectDB() {
	dsn := AppConfig.DatabaseURL
	if dsn == "" {
		log.Fatal("DATABASE_URL is not configured; call config.LoadConfig() first")
	}

	var err error
	DB, err = gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, // Neon PgBouncer pooler-এ prepared statement এরর এড়াতে
	}), &gorm.Config{
		PrepareStmt: false,
		Logger:      logger.Default.LogMode(logger.Error), // অপ্রয়োজনীয় SLOW SQL ওয়ার্নিং লুকিয়ে শুধু আসল এরর দেখাবে
	})
	if err != nil {
		log.Fatal("Failed to connect to Cloud PostgreSQL: ", err)
	}

	// Neon serverless কানেকশন স্থিতিশীল রাখতে পুল সেটিংস
	if sqlDB, poolErr := DB.DB(); poolErr == nil {
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	fmt.Println("🚀 Cloud PostgreSQL (Neon) Connected Successfully!")
}
