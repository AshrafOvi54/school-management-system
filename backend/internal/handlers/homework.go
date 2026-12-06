package handlers

import (
	"net/http"
	"strings"
	"time"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type HomeworkInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	ClassID     uint   `json:"class_id" binding:"required"`
	SubjectID   uint   `json:"subject_id" binding:"required"`
	DueDate     string `json:"due_date" binding:"required"` // Use YYYY-MM-DD.
}

type SubmitHomeworkInput struct {
	Note string `json:"note"`
}

// CreateHomework assigns an activity to a class.
func CreateHomework(c *gin.Context) {
	var input HomeworkInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := time.Parse("2006-01-02", input.DueDate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due_date format; expected YYYY-MM-DD"})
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

	userIDVal, _ := c.Get("userID")
	teacherID, ok := userIDVal.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user session"})
		return
	}

	hw := models.Homework{
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		ClassID:     input.ClassID,
		SubjectID:   input.SubjectID,
		TeacherID:   teacherID,
		DueDate:     input.DueDate,
	}

	if err := config.DB.Create(&hw).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign homework"})
		return
	}

	config.DB.Preload("Class").Preload("Subject").Preload("Teacher").First(&hw, hw.ID)
	c.JSON(http.StatusCreated, gin.H{"message": "Homework assigned successfully!", "homework": hw})
}

// GetHomework lists assignments visible to the signed-in user.
func GetHomework(c *gin.Context) {
	userRole, _ := c.Get("userRole")
	userID, _ := c.Get("userID")
	roleStr, _ := userRole.(string)

	query := config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Order("due_date asc, id desc")

	var student models.Student
	isStudent := roleStr == string(models.RoleStudent)
	if isStudent {
		if err := config.DB.Where("user_id = ?", userID).First(&student).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student profile not found"})
			return
		}
		query = query.Where("class_id = ?", student.ClassID)
	} else {
		if classID := strings.TrimSpace(c.Query("class_id")); classID != "" {
			query = query.Where("class_id = ?", classID)
		}
		if subjectID := strings.TrimSpace(c.Query("subject_id")); subjectID != "" {
			query = query.Where("subject_id = ?", subjectID)
		}
	}

	var homeworks []models.Homework
	if err := query.Find(&homeworks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch homework"})
		return
	}

	subMap := make(map[uint]models.HomeworkSubmission)
	if isStudent {
		var subs []models.HomeworkSubmission
		config.DB.Where("student_id = ?", student.ID).Find(&subs)
		for _, s := range subs {
			subMap[s.HomeworkID] = s
		}
	}

	type subCountRow struct {
		HomeworkID uint
		Total      int64
	}
	countMap := make(map[uint]int64)
	if !isStudent {
		var rows []subCountRow
		config.DB.Model(&models.HomeworkSubmission{}).
			Select("homework_id, COUNT(*) as total").
			Group("homework_id").
			Scan(&rows)
		for _, r := range rows {
			countMap[r.HomeworkID] = r.Total
		}
	}

	result := make([]gin.H, 0, len(homeworks))
	for _, hw := range homeworks {
		item := gin.H{
			"id":               hw.ID,
			"title":            hw.Title,
			"description":      hw.Description,
			"class_id":         hw.ClassID,
			"class":            hw.Class,
			"subject_id":       hw.SubjectID,
			"subject":          hw.Subject,
			"teacher_id":       hw.TeacherID,
			"teacher":          hw.Teacher,
			"due_date":         hw.DueDate,
			"created_at":       hw.CreatedAt,
			"submission_count": countMap[hw.ID],
		}
		if isStudent {
			if sub, ok := subMap[hw.ID]; ok {
				item["submitted"] = true
				item["submission_note"] = sub.Note
				item["submitted_at"] = sub.SubmittedAt
			} else {
				item["submitted"] = false
			}
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"homework": result})
}

// UpdateHomework changes an assignment owned by the teacher or an admin.
func UpdateHomework(c *gin.Context) {
	id := c.Param("id")
	var hw models.Homework
	if err := config.DB.First(&hw, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Homework not found"})
		return
	}

	userRole, _ := c.Get("userRole")
	userID, _ := c.Get("userID")
	if roleStr, _ := userRole.(string); roleStr != string(models.RoleAdmin) {
		if uid, ok := userID.(uint); !ok || hw.TeacherID != uid {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only edit homework you assigned"})
			return
		}
	}

	var input HomeworkInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := time.Parse("2006-01-02", input.DueDate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due_date format; expected YYYY-MM-DD"})
		return
	}

	if err := config.DB.Model(&hw).Updates(map[string]interface{}{
		"title":       strings.TrimSpace(input.Title),
		"description": strings.TrimSpace(input.Description),
		"class_id":    input.ClassID,
		"subject_id":  input.SubjectID,
		"due_date":    input.DueDate,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update homework"})
		return
	}

	config.DB.Preload("Class").Preload("Subject").Preload("Teacher").First(&hw, hw.ID)
	c.JSON(http.StatusOK, gin.H{"message": "Homework updated successfully!", "homework": hw})
}

// DeleteHomework removes an assignment owned by the teacher or an admin.
func DeleteHomework(c *gin.Context) {
	id := c.Param("id")
	var hw models.Homework
	if err := config.DB.First(&hw, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Homework not found"})
		return
	}

	userRole, _ := c.Get("userRole")
	userID, _ := c.Get("userID")
	if roleStr, _ := userRole.(string); roleStr != string(models.RoleAdmin) {
		if uid, ok := userID.(uint); !ok || hw.TeacherID != uid {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only delete homework you assigned"})
			return
		}
	}

	if err := config.DB.Delete(&hw).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete homework"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Homework deleted successfully!"})
}

// SubmitHomework records a student's completion and optional note.
func SubmitHomework(c *gin.Context) {
	hwID := c.Param("id")
	userID, _ := c.Get("userID")

	var student models.Student
	if err := config.DB.Where("user_id = ?", userID).First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student profile not found"})
		return
	}

	var hw models.Homework
	if err := config.DB.First(&hw, hwID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Homework not found"})
		return
	}

	if hw.ClassID != student.ClassID {
		c.JSON(http.StatusForbidden, gin.H{"error": "This homework is not assigned to your class"})
		return
	}

	var input SubmitHomeworkInput
	_ = c.ShouldBindJSON(&input)
	
	sub := models.HomeworkSubmission{
		HomeworkID:  hw.ID,
		StudentID:   student.ID,
		Note:        strings.TrimSpace(input.Note),
		Status:      "completed",
		SubmittedAt: time.Now(),
	}

	err := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "homework_id"}, {Name: "student_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"note", "status", "submitted_at", "updated_at"}),
	}).Create(&sub).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit homework"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Homework marked as completed!", "submission": sub})
}

// GetHomeworkSubmissions lists the students who completed an assignment.
func GetHomeworkSubmissions(c *gin.Context) {
	hwID := c.Param("id")
	var subs []models.HomeworkSubmission
	if err := config.DB.Preload("Student.User").Where("homework_id = ?", hwID).Order("submitted_at desc").Find(&subs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch submissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"submissions": subs})
}
