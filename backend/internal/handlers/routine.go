package handlers

import (
	"net/http"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type RoutineInput struct {
	ClassID   uint   `json:"class_id" binding:"required"`
	SubjectID uint   `json:"subject_id" binding:"required"`
	TeacherID *uint  `json:"teacher_id"`
	DayOfWeek string `json:"day_of_week" binding:"required"`
	StartTime string `json:"start_time" binding:"required"`
	EndTime   string `json:"end_time" binding:"required"`
	RoomNo    string `json:"room_no"`
}

var validDays = map[string]string{
	"saturday":  "Saturday",
	"sunday":    "Sunday",
	"monday":    "Monday",
	"tuesday":   "Tuesday",
	"wednesday": "Wednesday",
	"thursday":  "Thursday",
	"friday":    "Friday",
}

// CreateRoutine: অ্যাডমিন যেকোনো ক্লাসের জন্য রুটিন স্লট তৈরি করবে
func CreateRoutine(c *gin.Context) {
	var input RoutineInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dayCanonical, ok := validDays[strings.ToLower(strings.TrimSpace(input.DayOfWeek))]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid day_of_week"})
		return
	}

	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class not found"})
		return
	}

	var subject models.Subject
	if err := config.DB.First(&subject, input.SubjectID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Subject not found"})
		return
	}

	var teacherID *uint
	if input.TeacherID != nil && *input.TeacherID > 0 {
		var teacher models.User
		if err := config.DB.Where("id = ? AND role = ?", *input.TeacherID, models.RoleTeacher).First(&teacher).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Teacher not found"})
			return
		}
		teacherID = input.TeacherID
	}

	room := strings.TrimSpace(input.RoomNo)
	if room == "" {
		room = class.RoomNo
	}

	routine := models.ClassRoutine{
		ClassID:   input.ClassID,
		SubjectID: input.SubjectID,
		TeacherID: teacherID,
		DayOfWeek: dayCanonical,
		StartTime: strings.TrimSpace(input.StartTime),
		EndTime:   strings.TrimSpace(input.EndTime),
		RoomNo:    room,
	}

	if err := config.DB.Create(&routine).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create class routine"})
		return
	}

	config.DB.Preload("Class").Preload("Subject").Preload("Teacher").First(&routine, routine.ID)
	c.JSON(http.StatusCreated, gin.H{"message": "Routine slot added successfully!", "routine": routine})
}

// GetRoutines: রোল অনুযায়ী রুটিন তালিকা দেয় (স্টুডেন্ট শুধু নিজের ক্লাসের রুটিন দেখবে)
func GetRoutines(c *gin.Context) {
	userRole, _ := c.Get("userRole")
	userID, _ := c.Get("userID")
	roleStr, _ := userRole.(string)

	query := config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Order("id asc")

	if roleStr == string(models.RoleStudent) {
		var student models.Student
		if err := config.DB.Where("user_id = ?", userID).First(&student).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student profile not found"})
			return
		}
		query = query.Where("class_id = ?", student.ClassID)
	} else {
		if classID := strings.TrimSpace(c.Query("class_id")); classID != "" {
			query = query.Where("class_id = ?", classID)
		}
		if c.Query("my_only") == "true" && roleStr == string(models.RoleTeacher) {
			query = query.Where("teacher_id = ?", userID)
		}
	}

	if day := strings.TrimSpace(c.Query("day")); day != "" {
		if canonical, ok := validDays[strings.ToLower(day)]; ok {
			query = query.Where("day_of_week = ?", canonical)
		}
	}

	var routines []models.ClassRoutine
	if err := query.Find(&routines).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch class routines"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"routines": routines})
}

// UpdateRoutine: অ্যাডমিন রুটিন স্লট আপডেট করবে
func UpdateRoutine(c *gin.Context) {
	id := c.Param("id")
	var routine models.ClassRoutine
	if err := config.DB.First(&routine, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Routine slot not found"})
		return
	}

	var input RoutineInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dayCanonical, ok := validDays[strings.ToLower(strings.TrimSpace(input.DayOfWeek))]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid day_of_week"})
		return
	}

	var teacherID *uint
	if input.TeacherID != nil && *input.TeacherID > 0 {
		var teacher models.User
		if err := config.DB.Where("id = ? AND role = ?", *input.TeacherID, models.RoleTeacher).First(&teacher).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Teacher not found"})
			return
		}
		teacherID = input.TeacherID
	}

	if err := config.DB.Model(&routine).Updates(map[string]interface{}{
		"class_id":    input.ClassID,
		"subject_id":  input.SubjectID,
		"teacher_id":  teacherID,
		"day_of_week": dayCanonical,
		"start_time":  strings.TrimSpace(input.StartTime),
		"end_time":    strings.TrimSpace(input.EndTime),
		"room_no":     strings.TrimSpace(input.RoomNo),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update routine"})
		return
	}

	config.DB.Preload("Class").Preload("Subject").Preload("Teacher").First(&routine, routine.ID)
	c.JSON(http.StatusOK, gin.H{"message": "Routine updated successfully!", "routine": routine})
}

// DeleteRoutine: অ্যাডমিন রুটিন স্লট ডিলিট করবে
func DeleteRoutine(c *gin.Context) {
	id := c.Param("id")
	var routine models.ClassRoutine
	if err := config.DB.First(&routine, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Routine slot not found"})
		return
	}

	if err := config.DB.Delete(&routine).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete routine"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Routine deleted successfully!"})
}
