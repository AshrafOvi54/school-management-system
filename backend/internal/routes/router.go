package routes

import (
	"net/http"

	"school-management-backend/internal/handlers"
	"school-management-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter পুরো অ্যাপ্লিকেশনের পাবলিক, অথেনটিকেটেড, স্টাফ এবং অ্যাডমিন রাউটগুলো কনফিগার করে
func SetupRouter() *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	// আপলোড করা ছবিগুলো পরিবেশনের জন্য স্ট্যাটিক ফোল্ডার
	router.Static("/uploads", "./uploads")

	// ১. পাবলিক রাউটস (লগইন ছাড়াই অ্যাক্সেসযোগ্য)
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

	// ২. অথেনটিকেশন রাউটস
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/login", handlers.Login)
	}

	// ৩. প্রটেক্টেড রাউটস (সঠিক Bearer JWT টোকেন আবশ্যক)
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// বর্তমান ইউজার ইনফো, পাসওয়ার্ড পরিবর্তন ও নিরাপদ ইমেজ আপলোড
		protected.GET("/auth/me", handlers.GetMe)
		protected.PUT("/auth/change-password", handlers.ChangePassword)
		protected.POST("/upload", handlers.UploadImage)

		// সাধারণ একাডেমিক ও স্কুল তথ্য
		protected.GET("/school-profile", handlers.GetSchoolProfile)
		protected.GET("/classes", handlers.GetClasses)
		protected.GET("/teachers", handlers.GetTeachers)
		protected.GET("/subjects", handlers.GetSubjects)
		protected.GET("/exams", handlers.GetExams)
		protected.GET("/notices", handlers.GetNotices)
		protected.GET("/routines", handlers.GetRoutines)

		// হোমওয়ার্ক ও সাপোর্ট টিকিট (রোল-ভিত্তিক ফিল্টারিং হ্যান্ডলারেই করা)
		protected.GET("/homework", handlers.GetHomework)
		protected.POST("/support/tickets", handlers.CreateSupportTicket)
		protected.GET("/support/tickets/my", handlers.GetMySupportTickets)

		// স্টুডেন্ট নিজের হাজিরা, হোমওয়ার্ক সাবমিট ও নিজের রিপোর্ট কার্ড (IDOR-সেফ)
		protected.GET("/attendance/my-report", handlers.GetMyAttendanceReport)
		protected.GET("/reports/student/:student_id/exam/:exam_id", handlers.GetStudentReportCard)

		// শিক্ষক নিজের হাজিরার রিপোর্ট দেখবেন
		teacherRoutes := protected.Group("/")
		teacherRoutes.Use(middleware.RoleGuard("teacher"))
		{
			teacherRoutes.GET("/teacher-attendance/my-report", handlers.GetMyTeacherAttendanceReport)
		}

		studentRoutes := protected.Group("/")
		studentRoutes.Use(middleware.RoleGuard("student"))
		{
			studentRoutes.POST("/homework/:id/submit", handlers.SubmitHomework)
		}

		// স্টাফ রাউটস: শুধুমাত্র Admin এবং Teacher অ্যাক্সেস পাবে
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

		// অ্যাডমিন রাউটস: শুধুমাত্র Admin অ্যাক্সেস পাবে (সম্পূর্ণ CRUD + অ্যাডমিশন + হেল্পলাইন + সেটিংস)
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

			// অ্যাডমিন শিক্ষকদের হাজিরা নেবেন ও ক্লাস রুটিন সেট করবেন
			adminRoutes.GET("/teacher-attendance", handlers.GetTeacherAttendance)
			adminRoutes.POST("/teacher-attendance/mark", handlers.MarkTeacherAttendance)

			adminRoutes.POST("/routines", handlers.CreateRoutine)
			adminRoutes.PUT("/routines/:id", handlers.UpdateRoutine)
			adminRoutes.DELETE("/routines/:id", handlers.DeleteRoutine)
		}
	}

	return router
}
