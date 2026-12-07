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
<<<<<<< HEAD
	// ১. .env ফাইল লোড করা
=======
>>>>>>> origin/main
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, reading system env")
	}

<<<<<<< HEAD
	// ২. সব প্রয়োজনীয় কনফিগারেশন ও সিক্রেট কী স্টার্টআপেই যাচাই করা
=======
>>>>>>> origin/main
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Configuration Error: %v", err)
	}

<<<<<<< HEAD
	// ৩. ডাটাবেজ কানেকশন ও স্মার্ট অটো-মাইগ্রেশন:
	// সব নতুন টেবিল/কলাম আগে থেকেই থাকলে প্রতিবার ৭০+ সেকেন্ডের ভারী মাইগ্রেশন স্কিপ করে দ্রুত সার্ভার চালু করবে।
=======
>>>>>>> origin/main
	config.ConnectDB()

	needsMigration := os.Getenv("RUN_MIGRATIONS") == "true" ||
		!config.DB.Migrator().HasTable(&models.SchoolProfile{}) ||
		!config.DB.Migrator().HasTable(&models.TeacherProfile{}) ||
		!config.DB.Migrator().HasTable(&models.HomeworkSubmission{}) ||
		!config.DB.Migrator().HasTable(&models.AdmissionRequest{}) ||
		!config.DB.Migrator().HasTable(&models.SupportTicket{}) ||
<<<<<<< HEAD
		!config.DB.Migrator().HasTable(&models.TeacherAttendance{}) ||
		!config.DB.Migrator().HasTable(&models.ClassRoutine{}) ||
=======
>>>>>>> origin/main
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
<<<<<<< HEAD
				&models.TeacherAttendance{},
=======
>>>>>>> origin/main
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
<<<<<<< HEAD
				&models.ClassRoutine{},
=======
>>>>>>> origin/main
			)
			if err == nil {
				break
			}
<<<<<<< HEAD
			log.Printf("⚠️ AutoMigrate attempt %d failed (%v); reconnecting...", attempt, err)
=======
			log.Printf("AutoMigrate attempt %d failed (%v); reconnecting...", attempt, err)
>>>>>>> origin/main
			time.Sleep(2 * time.Second)
			config.ConnectDB()
		}
		if err != nil {
			log.Fatal("AutoMigrate Failed: ", err)
		}
<<<<<<< HEAD
		log.Println("✅ All Tables Migrated Successfully!")
	} else {
		log.Println("✅ Database schema already up-to-date (fast boot).")
	}

	// ৪. ক্লাস ১–১০, ডিফল্ট স্কুল প্রোফাইল ও uploads ফোল্ডার নিশ্চিত করা
=======
		log.Println("All tables migrated successfully.")
	} else {
		log.Println("Database schema is up to date.")
	}

>>>>>>> origin/main
	config.EnsureDefaultSchoolData()
	if err := os.MkdirAll("uploads", 0o755); err != nil {
		log.Printf("Warning: could not create uploads directory: %v", err)
	}

<<<<<<< HEAD
	// ৫. রাউটার সেটআপ ও HTTP সার্ভার তৈরি
=======
>>>>>>> origin/main
	router := routes.SetupRouter()
	srv := &http.Server{
		Addr:              ":" + config.AppConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

<<<<<<< HEAD
	// ৬. আলাদা Goroutine-এ সার্ভার চালু করা যাতে Graceful Shutdown সাপোর্ট করে
	go func() {
		log.Printf(" Server starting on port %s...", config.AppConfig.Port)
=======
	go func() {
		log.Printf("Server starting on port %s...", config.AppConfig.Port)
>>>>>>> origin/main
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

<<<<<<< HEAD
	// Ctrl+C বা SIGTERM পেলে নিরাপদে সার্ভার বন্ধ করা
=======
>>>>>>> origin/main
	quit, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-quit.Done()

<<<<<<< HEAD
	log.Println("🛑 Shutting down server gracefully...")
=======
	log.Println("Shutting down server...")
>>>>>>> origin/main
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
<<<<<<< HEAD
	log.Println(" Server exited cleanly.")
=======
	log.Println("Server exited cleanly.")
>>>>>>> origin/main
}

/*cd "E:\web-technology\Project\School Menagement copy\backend"
go run cmd/api/main.go

cd "E:\web-technology\Project\School Menagement copy\frontend"
npm run dev
*/
