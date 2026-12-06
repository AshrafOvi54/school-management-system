package handlers

import (
	"net/http"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// PublicAdmissionInput contains the details submitted in an admission application.
type PublicAdmissionInput struct {
	StudentName    string `json:"student_name" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	DesiredClassID uint   `json:"desired_class_id" binding:"required"`
	GuardianPhone  string `json:"guardian_phone" binding:"required"`
	BloodGroup     string `json:"blood_group"`
	PreviousSchool string `json:"previous_school"`
}

// PublicHelplineInput contains the details submitted with a helpline inquiry.
type PublicHelplineInput struct {
	SenderName  string `json:"sender_name" binding:"required"`
	SenderEmail string `json:"sender_email" binding:"required,email"`
	SenderPhone string `json:"sender_phone"`
	Category    string `json:"category"`
	Subject     string `json:"subject" binding:"required"`
	Message     string `json:"message" binding:"required"`
}

// GetSchoolOverview returns the school details shown on the public homepage.
func GetSchoolOverview(c *gin.Context) {
	var school models.SchoolProfile
	config.DB.First(&school)

	var totalStudents int64
	var totalTeachers int64
	var totalClasses int64
	var totalSubjects int64

	config.DB.Model(&models.Student{}).Count(&totalStudents)
	config.DB.Model(&models.User{}).Where("role = ?", models.RoleTeacher).Count(&totalTeachers)
	config.DB.Model(&models.Class{}).Count(&totalClasses)
	config.DB.Model(&models.Subject{}).Count(&totalSubjects)

	var classes []models.Class
	config.DB.Order("id asc").Find(&classes)

	type classCountRow struct {
		ClassID uint
		Total   int64
	}
	var countRows []classCountRow
	config.DB.Model(&models.Student{}).
		Select("class_id, COUNT(*) as total").
		Group("class_id").
		Scan(&countRows)

	countMap := make(map[uint]int64, len(countRows))
	for _, r := range countRows {
		countMap[r.ClassID] = r.Total
	}

	publicClasses := make([]gin.H, 0, len(classes))
	for _, cls := range classes {
		publicClasses = append(publicClasses, gin.H{
			"id":            cls.ID,
			"name":          cls.Name,
			"section":       cls.Section,
			"room_no":       cls.RoomNo,
			"student_count": countMap[cls.ID],
		})
	}

	var teacherUsers []models.User
	config.DB.Where("role = ?", models.RoleTeacher).Order("id asc").Find(&teacherUsers)

	var profiles []models.TeacherProfile
	config.DB.Find(&profiles)
	profileMap := make(map[uint]models.TeacherProfile, len(profiles))
	for _, p := range profiles {
		profileMap[p.UserID] = p
	}

	publicTeachers := make([]gin.H, 0, len(teacherUsers))
	for _, t := range teacherUsers {
		prof := profileMap[t.ID]
		designation := prof.Designation
		if designation == "" {
			designation = "Academic Faculty"
		}
		publicTeachers = append(publicTeachers, gin.H{
			"id":                t.ID,
			"name":              t.Name,
			"designation":       designation,
			"qualification":     prof.Qualification,
			"subject_specialty": prof.SubjectSpecialty,
			"experience_years":  prof.ExperienceYears,
			"bio":               prof.Bio,
			"avatar_url":        prof.AvatarURL,
		})
	}

	var notices []models.Notice
	config.DB.Where("target_role = ?", "all").Order("created_at desc").Limit(6).Find(&notices)

	c.JSON(http.StatusOK, gin.H{
		"school": school,
		"stats": gin.H{
			"total_students": totalStudents,
			"total_teachers": totalTeachers,
			"total_classes":  totalClasses,
			"total_subjects": totalSubjects,
		},
		"classes":  publicClasses,
		"teachers": publicTeachers,
		"notices":  notices,
	})
}

// SubmitPublicAdmission saves an application for admin review.
func SubmitPublicAdmission(c *gin.Context) {
	var input PublicAdmissionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var class models.Class
	if err := config.DB.First(&class, input.DesiredClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Selected class not found"})
		return
	}

	var existingUser models.User
	if err := config.DB.Where("LOWER(email) = ?", email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "An account with this email already exists"})
		return
	}

	var existingReq models.AdmissionRequest
	if err := config.DB.Where("LOWER(email) = ? AND status = ?", email, "pending").First(&existingReq).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "An admission request with this email is already pending review"})
		return
	}

	req := models.AdmissionRequest{
		StudentName:    strings.TrimSpace(input.StudentName),
		Email:          email,
		DesiredClassID: input.DesiredClassID,
		GuardianPhone:  strings.TrimSpace(input.GuardianPhone),
		BloodGroup:     strings.TrimSpace(input.BloodGroup),
		PreviousSchool: strings.TrimSpace(input.PreviousSchool),
		Status:         "pending",
	}

	if err := config.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit admission application"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Admission application submitted! Admin will review and activate your account.",
		"admission": req,
	})
}

// SubmitPublicHelpline saves a question from a visitor or guardian.
func SubmitPublicHelpline(c *gin.Context) {
	var input PublicHelplineInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := strings.ToLower(strings.TrimSpace(input.Category))
	if category == "" {
		category = "general"
	}

	ticket := models.SupportTicket{
		SenderName:  strings.TrimSpace(input.SenderName),
		SenderEmail: strings.ToLower(strings.TrimSpace(input.SenderEmail)),
		SenderPhone: strings.TrimSpace(input.SenderPhone),
		Category:    category,
		Subject:     strings.TrimSpace(input.Subject),
		Message:     strings.TrimSpace(input.Message),
		Status:      "open",
		IsPublic:    true,
	}

	if err := config.DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit helpline request"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Your helpline inquiry has been received. Our office will contact you shortly!",
		"ticket":  ticket,
	})
}
