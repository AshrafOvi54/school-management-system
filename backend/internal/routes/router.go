package routes

import (
	"net/http"

	"school-management-backend/internal/handlers"
	"school-management-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter configures public, authenticated, staff, and admin API routes.
func SetupRouter() *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.Static("/uploads", "./uploads")

	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Backend is running!"})
	})

	publicRoutes := router.Group("/api/public")
	{
		publicRoutes.GET("/school-overview", handlers.GetSchoolOverview)
		publicRoutes.GET("/verify-result/:hash", handlers.VerifyResultPublicly)
		publicRoutes.POST("/admissions", handlers.SubmitPublicAdmission)
		publicRoutes.POST("/helpline", handlers.SubmitPublicHelpline)
	}

	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/login", handlers.Login)
	}

	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/auth/me", handlers.GetMe)
		protected.PUT("/auth/change-password", handlers.ChangePassword)
		protected.POST("/upload", handlers.UploadImage)

		protected.GET("/school-profile", handlers.GetSchoolProfile)
		protected.GET("/classes", handlers.GetClasses)
		protected.GET("/teachers", handlers.GetTeachers)
		protected.GET("/subjects", handlers.GetSubjects)
		protected.GET("/exams", handlers.GetExams)
		protected.GET("/notices", handlers.GetNotices)

		protected.GET("/homework", handlers.GetHomework)
		protected.POST("/support/tickets", handlers.CreateSupportTicket)
		protected.GET("/support/tickets/my", handlers.GetMySupportTickets)

		// Students can access only their own attendance and results.
		protected.GET("/attendance/my-report", handlers.GetMyAttendanceReport)
		protected.GET("/reports/student/:student_id/exam/:exam_id", handlers.GetStudentReportCard)

		studentRoutes := protected.Group("/")
		studentRoutes.Use(middleware.RoleGuard("student"))
		{
			studentRoutes.POST("/homework/:id/submit", handlers.SubmitHomework)
		}

		// Teachers and admins can manage classes, attendance, marks, and homework.
		staffRoutes := protected.Group("/")
		staffRoutes.Use(middleware.RoleGuard("admin", "teacher"))
		{
			staffRoutes.GET("/students", handlers.GetStudents)
			staffRoutes.POST("/attendance/mark", handlers.MarkAttendance)
			staffRoutes.GET("/attendance/class/:class_id", handlers.GetClassAttendance)
			staffRoutes.POST("/marks/submit", handlers.SubmitMarks)

			staffRoutes.POST("/homework", handlers.CreateHomework)
			staffRoutes.PUT("/homework/:id", handlers.UpdateHomework)
			staffRoutes.DELETE("/homework/:id", handlers.DeleteHomework)
			staffRoutes.GET("/homework/:id/submissions", handlers.GetHomeworkSubmissions)
		}

		// Administrative changes are limited to admins.
		adminRoutes := protected.Group("/admin")
		adminRoutes.Use(middleware.RoleGuard("admin"))
		{
			adminRoutes.GET("/dashboard-stats", handlers.GetDashboardStats)
			adminRoutes.PUT("/school-profile", handlers.UpdateSchoolProfile)

			adminRoutes.POST("/classes", handlers.CreateClass)
			adminRoutes.PUT("/classes/:id", handlers.UpdateClass)
			adminRoutes.DELETE("/classes/:id", handlers.DeleteClass)

			adminRoutes.POST("/students", handlers.CreateStudent)
			adminRoutes.PUT("/students/:id", handlers.UpdateStudent)
			adminRoutes.DELETE("/students/:id", handlers.DeleteStudent)

			adminRoutes.POST("/teachers", handlers.CreateTeacher)
			adminRoutes.PUT("/teachers/:id", handlers.UpdateTeacher)
			adminRoutes.DELETE("/teachers/:id", handlers.DeleteTeacher)

			adminRoutes.POST("/subjects", handlers.CreateSubject)
			adminRoutes.PUT("/subjects/:id", handlers.UpdateSubject)
			adminRoutes.DELETE("/subjects/:id", handlers.DeleteSubject)

			adminRoutes.POST("/exams", handlers.CreateExam)
			adminRoutes.PUT("/exams/:id", handlers.UpdateExam)
			adminRoutes.DELETE("/exams/:id", handlers.DeleteExam)

			adminRoutes.POST("/notices", handlers.CreateNotice)
			adminRoutes.PUT("/notices/:id", handlers.UpdateNotice)
			adminRoutes.DELETE("/notices/:id", handlers.DeleteNotice)

			adminRoutes.GET("/admissions", handlers.GetAdmissions)
			adminRoutes.PATCH("/admissions/:id", handlers.ReviewAdmission)

			adminRoutes.GET("/support/tickets", handlers.GetAllSupportTickets)
			adminRoutes.PATCH("/support/tickets/:id", handlers.UpdateSupportTicket)
		}
	}

	return router
}
