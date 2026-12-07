package handlers

import (
	"net/http"
	"time"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

<<<<<<< HEAD
// AttendanceEntry প্রতিটি স্টুডেন্টের হাজিরা এন্ট্রি
=======
// AttendanceEntry records one student's attendance status.
>>>>>>> origin/main
type AttendanceEntry struct {
	StudentID uint                    `json:"student_id" binding:"required"`
	Status    models.AttendanceStatus `json:"status" binding:"required"`
}

<<<<<<< HEAD
// MarkAttendanceInput ক্লাসের হাজিরা সাবমিট করার ইনপুট
type MarkAttendanceInput struct {
	ClassID uint              `json:"class_id" binding:"required"`
	Date    string            `json:"date" binding:"required"` // ফরম্যাট: YYYY-MM-DD
	Records []AttendanceEntry `json:"records" binding:"required,min=1"`
}

// MarkAttendance: শিক্ষক বা অ্যাডমিন ক্লাসের হাজিরা সেভ করবে (সম্পূর্ণ ভ্যালিডেশন সহ)
=======
// MarkAttendanceInput contains a class, date, and each student's attendance status.
type MarkAttendanceInput struct {
	ClassID uint              `json:"class_id" binding:"required"`
	Date    string            `json:"date" binding:"required"` // Format: YYYY-MM-DD
	Records []AttendanceEntry `json:"records" binding:"required,min=1"`
}

// MarkAttendance records attendance for a class.
>>>>>>> origin/main
func MarkAttendance(c *gin.Context) {
	var input MarkAttendanceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

<<<<<<< HEAD
	// ১. তারিখের ফরম্যাট YYYY-MM-DD সঠিক কি না যাচাই
=======
>>>>>>> origin/main
	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format; expected YYYY-MM-DD"})
		return
	}

<<<<<<< HEAD
	// ২. ক্লাসটি ডাটাবেজে আছে কি না যাচাই
=======
>>>>>>> origin/main
	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class not found"})
		return
	}

<<<<<<< HEAD
	// ৩. সব স্ট্যাটাস ভ্যালিড কি না এবং স্টুডেন্টরা সত্যিই এই ক্লাসের কি না তা যাচাই
=======
>>>>>>> origin/main
	studentIDs := make([]uint, 0, len(input.Records))
	for _, record := range input.Records {
		if !models.IsValidStatus(record.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendance status; allowed: present, absent, late"})
			return
		}
		studentIDs = append(studentIDs, record.StudentID)
	}

	var validCount int64
	if err := config.DB.Model(&models.Student{}).
		Where("class_id = ? AND id IN ?", input.ClassID, studentIDs).
		Count(&validCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify student class membership"})
		return
	}
	if int(validCount) != len(studentIDs) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "One or more students do not belong to the specified class"})
		return
	}

	var attendances []models.Attendance
	var absentStudentIDs []uint

	for _, record := range input.Records {
		attendances = append(attendances, models.Attendance{
			StudentID: record.StudentID,
			Date:      input.Date,
			Status:    record.Status,
		})

		if record.Status == models.StatusAbsent {
			absentStudentIDs = append(absentStudentIDs, record.StudentID)
		}
	}

<<<<<<< HEAD
	// ৪. GORM Upsert: আগে থাকলে আপডেট হবে, না থাকলে নতুন তৈরি হবে
=======
>>>>>>> origin/main
	err := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "student_id"}, {Name: "date"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "updated_at"}),
	}).Create(&attendances).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save attendance"})
		return
	}

<<<<<<< HEAD
	// ৫. GOROUTINE কল: অনুপস্থিত স্টুডেন্ট থাকলে ব্যাকগ্রাউন্ডে গার্ডিয়ান অ্যালার্ট পাঠানো
=======
>>>>>>> origin/main
	if len(absentStudentIDs) > 0 {
		var students []models.Student
		if err := config.DB.Preload("User").Where("id IN ?", absentStudentIDs).Find(&students).Error; err == nil {
			var alertList []utils.AbsentStudentInfo
			for _, s := range students {
				alertList = append(alertList, utils.AbsentStudentInfo{
					Name:          s.User.Name,
					RollNumber:    s.RollNumber,
					GuardianPhone: s.GuardianPhone,
					Date:          input.Date,
				})
			}
			utils.SendAbsenceAlertsAsync(alertList)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Attendance recorded successfully!",
		"total_recorded": len(attendances),
		"absent_count":   len(absentStudentIDs),
	})
}

<<<<<<< HEAD
// GetClassAttendance: নির্দিষ্ট ক্লাসের কোনো নির্দিষ্ট দিনের হাজিরা শিট দেখা
=======
// GetClassAttendance returns attendance for a class on a given date.
>>>>>>> origin/main
func GetClassAttendance(c *gin.Context) {
	classID := c.Param("class_id")
	date := c.DefaultQuery("date", time.Now().Format("2006-01-02"))

	if _, err := time.Parse("2006-01-02", date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format; expected YYYY-MM-DD"})
		return
	}

	var attendances []models.Attendance
	err := config.DB.
		Joins("JOIN students ON students.id = attendances.student_id").
		Preload("Student.User").
		Where("students.class_id = ? AND attendances.date = ?", classID, date).
		Find(&attendances).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"class_id":    classID,
		"date":        date,
		"attendances": attendances,
	})
}

<<<<<<< HEAD
// GetMyAttendanceReport: লগইন করা স্টুডেন্ট নিজের হাজিরার পার্সেন্টেজ ও হিস্ট্রি দেখবে
=======
// GetMyAttendanceReport returns the signed-in student's attendance history and rate.
>>>>>>> origin/main
func GetMyAttendanceReport(c *gin.Context) {
	userID, _ := c.Get("userID")

	var student models.Student
	if err := config.DB.Where("user_id = ?", userID).First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student profile not found for this user"})
		return
	}

	var records []models.Attendance
	if err := config.DB.Where("student_id = ?", student.ID).Order("date desc").Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendance records"})
		return
	}

	totalDays := len(records)
	presentCount := 0
	for _, r := range records {
		if r.Status == models.StatusPresent || r.Status == models.StatusLate {
			presentCount++
		}
	}

	percentage := 0.0
	if totalDays > 0 {
		percentage = (float64(presentCount) / float64(totalDays)) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"student_id":   student.ID,
		"total_days":   totalDays,
		"present_days": presentCount,
		"percentage":   percentage,
		"recent_logs":  records,
	})
}
<<<<<<< HEAD

// TeacherAttendanceEntry অ্যাডমিনের মাধ্যমে শিক্ষকের হাজিরা এন্ট্রি
type TeacherAttendanceEntry struct {
	TeacherID uint                    `json:"teacher_id" binding:"required"`
	Status    models.AttendanceStatus `json:"status" binding:"required"`
}

// MarkTeacherAttendanceInput শিক্ষকদের দৈনিক হাজিরা ইনপুট
type MarkTeacherAttendanceInput struct {
	Date    string                   `json:"date" binding:"required"` // ফরম্যাট: YYYY-MM-DD
	Records []TeacherAttendanceEntry `json:"records" binding:"required,min=1"`
}

// MarkTeacherAttendance: অ্যাডমিন শিক্ষকদের দৈনিক হাজিরা নেবেন (Upsert সহ)
func MarkTeacherAttendance(c *gin.Context) {
	var input MarkTeacherAttendanceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := time.Parse("2006-01-02", input.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format; expected YYYY-MM-DD"})
		return
	}

	teacherIDs := make([]uint, 0, len(input.Records))
	for _, r := range input.Records {
		if !models.IsValidStatus(r.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendance status; allowed: present, absent, late"})
			return
		}
		teacherIDs = append(teacherIDs, r.TeacherID)
	}

	// পাঠানো আইডিগুলো আসলেই teacher রোলের ইউজার কি না যাচাই
	var validCount int64
	if err := config.DB.Model(&models.User{}).
		Where("role = ? AND id IN ?", models.RoleTeacher, teacherIDs).
		Count(&validCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify teachers"})
		return
	}
	if int(validCount) != len(teacherIDs) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "One or more IDs are invalid or duplicate teachers"})
		return
	}

	attendances := make([]models.TeacherAttendance, 0, len(input.Records))
	absentCount := 0
	for _, r := range input.Records {
		attendances = append(attendances, models.TeacherAttendance{
			TeacherID: r.TeacherID,
			Date:      input.Date,
			Status:    r.Status,
		})
		if r.Status == models.StatusAbsent {
			absentCount++
		}
	}

	if err := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "teacher_id"}, {Name: "date"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "updated_at"}),
	}).Create(&attendances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save teacher attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Teacher attendance saved successfully!",
		"total_recorded": len(attendances),
		"absent_count":   absentCount,
	})
}

// GetTeacherAttendance: অ্যাডমিন নির্দিষ্ট তারিখের সব শিক্ষকের হাজিরা দেখবেন
func GetTeacherAttendance(c *gin.Context) {
	date := c.DefaultQuery("date", time.Now().Format("2006-01-02"))
	if _, err := time.Parse("2006-01-02", date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format; expected YYYY-MM-DD"})
		return
	}

	var records []models.TeacherAttendance
	if err := config.DB.Preload("Teacher").Where("date = ?", date).Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch teacher attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"date":        date,
		"attendances": records,
	})
}

// GetMyTeacherAttendanceReport: লগইন করা শিক্ষক নিজের হাজিরার রিপোর্ট দেখবেন
func GetMyTeacherAttendanceReport(c *gin.Context) {
	userID, _ := c.Get("userID")

	var records []models.TeacherAttendance
	if err := config.DB.Where("teacher_id = ?", userID).Order("date desc").Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch teacher attendance report"})
		return
	}

	totalDays := len(records)
	presentCount := 0
	for _, r := range records {
		if r.Status == models.StatusPresent || r.Status == models.StatusLate {
			presentCount++
		}
	}

	percentage := 0.0
	if totalDays > 0 {
		percentage = (float64(presentCount) / float64(totalDays)) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"teacher_id":   userID,
		"total_days":   totalDays,
		"present_days": presentCount,
		"percentage":   percentage,
		"recent_logs":  records,
	})
}
=======
>>>>>>> origin/main
