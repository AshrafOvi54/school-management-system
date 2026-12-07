package handlers

import (
	"net/http"
	"strings"
	"time"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type CreateNoticeInput struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content" binding:"required"`
	TargetRole string `json:"target_role"` // "all", "student", "teacher"
}

<<<<<<< HEAD
// CreateNotice: অ্যাডমিন নতুন নোটিশ পাবলিশ করবে
=======
// CreateNotice publishes a notice for selected user roles.
>>>>>>> origin/main
func CreateNotice(c *gin.Context) {
	var input CreateNoticeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target := strings.ToLower(strings.TrimSpace(input.TargetRole))
	if target == "" {
		target = "all"
	}
	if target != "all" && target != "student" && target != "teacher" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target_role; allowed: all, student, teacher"})
		return
	}

	notice := models.Notice{
		Title:      strings.TrimSpace(input.Title),
		Content:    strings.TrimSpace(input.Content),
		TargetRole: target,
	}

	if err := config.DB.Create(&notice).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to post notice"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Notice published successfully!", "notice": notice})
}

<<<<<<< HEAD
// UpdateNotice: অ্যাডমিন বিদ্যমান নোটিশ এডিট করবে
=======
// UpdateNotice changes an existing notice.
>>>>>>> origin/main
func UpdateNotice(c *gin.Context) {
	id := c.Param("id")
	var notice models.Notice
	if err := config.DB.First(&notice, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notice not found"})
		return
	}

	var input CreateNoticeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target := strings.ToLower(strings.TrimSpace(input.TargetRole))
	if target == "" {
		target = "all"
	}
	if target != "all" && target != "student" && target != "teacher" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target_role; allowed: all, student, teacher"})
		return
	}

	if err := config.DB.Model(&notice).Updates(models.Notice{
		Title:      strings.TrimSpace(input.Title),
		Content:    strings.TrimSpace(input.Content),
		TargetRole: target,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update notice"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notice updated successfully!", "notice": notice})
}

<<<<<<< HEAD
// DeleteNotice: অ্যাডমিন নোটিশ ডিলিট করবে
=======
// DeleteNotice removes a notice.
>>>>>>> origin/main
func DeleteNotice(c *gin.Context) {
	id := c.Param("id")
	var notice models.Notice
	if err := config.DB.First(&notice, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notice not found"})
		return
	}

	if err := config.DB.Delete(&notice).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete notice"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notice deleted successfully!"})
}

<<<<<<< HEAD
// GetNotices: ইউজাররা তাদের রোলের জন্য প্রযোজ্য নোটিশ দেখতে পারবে
=======
// GetNotices returns notices visible to the signed-in user's role.
>>>>>>> origin/main
func GetNotices(c *gin.Context) {
	userRole, _ := c.Get("userRole")

	var notices []models.Notice
	query := config.DB.Order("created_at desc")
	if roleStr, ok := userRole.(string); ok && roleStr == string(models.RoleAdmin) {
<<<<<<< HEAD
		// অ্যাডমিন সব নোটিশ দেখতে পারবে
=======
>>>>>>> origin/main
	} else {
		query = query.Where("target_role = 'all' OR target_role = ?", userRole)
	}

	if err := query.Find(&notices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notices"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"notices": notices})
}

<<<<<<< HEAD
// GetDashboardStats: অ্যাডমিনের জন্য লাইভ অ্যানালিটিক্স, অ্যাডমিশন পেন্ডিং ও সাপোর্ট টিকিট কাউন্ট
=======
// GetDashboardStats returns school totals and pending requests for the admin dashboard.
>>>>>>> origin/main
func GetDashboardStats(c *gin.Context) {
	var totalStudents int64
	var totalTeachers int64
	var totalClasses int64
	var totalSubjects int64
	var totalExams int64
	var todayPresent int64
	var todayAbsent int64
	var pendingAdmissions int64
	var openTickets int64
	var totalHomework int64

	today := time.Now().Format("2006-01-02")

	if err := config.DB.Model(&models.Student{}).Count(&totalStudents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count students"})
		return
	}
	config.DB.Model(&models.User{}).Where("role = ?", models.RoleTeacher).Count(&totalTeachers)
	config.DB.Model(&models.Class{}).Count(&totalClasses)
	config.DB.Model(&models.Subject{}).Count(&totalSubjects)
	config.DB.Model(&models.Exam{}).Count(&totalExams)
	config.DB.Model(&models.Homework{}).Count(&totalHomework)
	config.DB.Model(&models.AdmissionRequest{}).Where("status = ?", "pending").Count(&pendingAdmissions)
	config.DB.Model(&models.SupportTicket{}).Where("status <> ?", "resolved").Count(&openTickets)

	config.DB.Model(&models.Attendance{}).Where("date = ? AND status = ?", today, models.StatusPresent).Count(&todayPresent)
	config.DB.Model(&models.Attendance{}).Where("date = ? AND status = ?", today, models.StatusAbsent).Count(&todayAbsent)

	attendanceRate := 0.0
	totalAttendanceToday := todayPresent + todayAbsent
	if totalAttendanceToday > 0 {
		attendanceRate = (float64(todayPresent) / float64(totalAttendanceToday)) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"total_students":              totalStudents,
		"total_teachers":              totalTeachers,
		"total_classes":               totalClasses,
		"total_subjects":              totalSubjects,
		"total_exams":                 totalExams,
		"total_homework":              totalHomework,
		"pending_admissions":          pendingAdmissions,
		"open_tickets":                openTickets,
		"today_present":               todayPresent,
		"today_absent":                todayAbsent,
		"today_attendance_rate_%":     attendanceRate,
		"today_attendance_percentage": attendanceRate,
	})
}
