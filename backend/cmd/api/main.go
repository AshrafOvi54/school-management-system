package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/routes"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, reading system env")
	}

	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Configuration Error: %v", err)
	}

	config.ConnectDB()

	needsMigration := os.Getenv("RUN_MIGRATIONS") == "true" ||
		!config.DB.Migrator().HasTable(&models.SchoolProfile{}) ||
		!config.DB.Migrator().HasTable(&models.TeacherProfile{}) ||
		!config.DB.Migrator().HasTable(&models.HomeworkSubmission{}) ||
		!config.DB.Migrator().HasTable(&models.AdmissionRequest{}) ||
		!config.DB.Migrator().HasTable(&models.SupportTicket{}) ||
		!config.DB.Migrator().HasColumn(&models.Student{}, "avatar_url")

	if needsMigration {
		var err error
		for attempt := 1; attempt <= 3; attempt++ {
			err = config.DB.AutoMigrate(
				&models.User{},
				&models.Class{},
				&models.Student{},
				&models.TeacherProfile{},
				&models.Attendance{},
				&models.Subject{},
				&models.Exam{},
				&models.Mark{},
				&models.Notice{},
				&models.ResultVerification{},
				&models.SchoolProfile{},
				&models.Homework{},
				&models.HomeworkSubmission{},
				&models.AdmissionRequest{},
				&models.SupportTicket{},
			)
			if err == nil {
				break
			}
			log.Printf("AutoMigrate attempt %d failed (%v); reconnecting...", attempt, err)
			time.Sleep(2 * time.Second)
			config.ConnectDB()
		}
		if err != nil {
			log.Fatal("AutoMigrate Failed: ", err)
		}
		log.Println("All tables migrated successfully.")
	} else {
		log.Println("Database schema is up to date.")
	}

	config.EnsureDefaultSchoolData()
	if err := os.MkdirAll("uploads", 0o755); err != nil {
		log.Printf("Warning: could not create uploads directory: %v", err)
	}

	router := routes.SetupRouter()
	srv := &http.Server{
		Addr:              ":" + config.AppConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s...", config.AppConfig.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-quit.Done()

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited cleanly.")
}
