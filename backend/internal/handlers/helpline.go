package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type ReviewAdmissionInput struct {
<<<<<<< HEAD
	Action     string `json:"action" binding:"required"` // "approve" বা "reject"
=======
	Action     string `json:"action" binding:"required"` // "approve" or "reject"
>>>>>>> origin/main
	RollNumber string `json:"roll_number"`
	Password   string `json:"password"`
	AdminNote  string `json:"admin_note"`
}

type CreateTicketInput struct {
	Category string `json:"category"`
	Subject  string `json:"subject" binding:"required"`
	Message  string `json:"message" binding:"required"`
}

type UpdateTicketInput struct {
	Status     string `json:"status" binding:"required"` // open, in_progress, resolved
	AdminReply string `json:"admin_reply"`
}

<<<<<<< HEAD
// GetAdmissions: অ্যাডমিন পাবলিক ওয়েবসাইট থেকে আসা ভর্তির আবেদনগুলো দেখবে
=======
// GetAdmissions lists online applications for review.
>>>>>>> origin/main
func GetAdmissions(c *gin.Context) {
	var requests []models.AdmissionRequest
	query := config.DB.Preload("DesiredClass").Order("created_at desc")
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&requests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch admission requests"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"admissions": requests})
}

<<<<<<< HEAD
// ReviewAdmission: অ্যাডমিন ভর্তির আবেদন Approve বা Reject করবে; Approve করলে Transaction-এ স্টুডেন্ট অ্যাকাউন্ট তৈরি হবে
=======
// ReviewAdmission approves or rejects an application and creates an account when approved.
>>>>>>> origin/main
func ReviewAdmission(c *gin.Context) {
	id := c.Param("id")
	var req models.AdmissionRequest
	if err := config.DB.First(&req, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Admission request not found"})
		return
	}

	if req.Status != "pending" {
		c.JSON(http.StatusConflict, gin.H{"error": "This admission request has already been reviewed"})
		return
	}

	var input ReviewAdmissionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	action := strings.ToLower(strings.TrimSpace(input.Action))
	if action != "approve" && action != "reject" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Action must be 'approve' or 'reject'"})
		return
	}

	if action == "reject" {
		if err := config.DB.Model(&req).Updates(map[string]interface{}{
			"status":     "rejected",
			"admin_note": strings.TrimSpace(input.AdminNote),
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject admission"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Admission application rejected", "admission": req})
		return
	}

<<<<<<< HEAD
	// Approve ফ্লো: Transaction দিয়ে User + Student প্রোফাইল তৈরি
=======
>>>>>>> origin/main
	tempPass := strings.TrimSpace(input.Password)
	if tempPass == "" {
		tempPass = "studentpass123"
	}
	roll := strings.TrimSpace(input.RollNumber)
	if roll == "" {
		roll = fmt.Sprintf("ADM-%d", req.ID)
	}

	hashedPass, err := utils.HashPassword(tempPass)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	user := models.User{
		Name:     req.StudentName,
		Email:    req.Email,
		Password: hashedPass,
		Role:     models.RoleStudent,
	}
	if err := tx.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered as a user"})
		return
	}

	student := models.Student{
		UserID:        user.ID,
		ClassID:       req.DesiredClassID,
		RollNumber:    roll,
		GuardianPhone: req.GuardianPhone,
		BloodGroup:    req.BloodGroup,
	}
	if err := tx.Create(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create student profile"})
		return
	}

	if err := tx.Model(&req).Updates(map[string]interface{}{
		"status":     "approved",
		"admin_note": strings.TrimSpace(input.AdminNote),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update admission status"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit admission approval"})
		return
	}
	committed = true

	c.JSON(http.StatusOK, gin.H{
		"message":            "Admission approved and student account activated!",
		"student_id":         student.ID,
		"roll_number":        roll,
		"temporary_password": tempPass,
	})
}

<<<<<<< HEAD
// CreateSupportTicket: লগইন করা স্টুডেন্ট বা শিক্ষক হেল্পডেস্কে টিকিট পাঠাতে পারবে
=======
// CreateSupportTicket lets a signed-in student or teacher contact the help desk.
>>>>>>> origin/main
func CreateSupportTicket(c *gin.Context) {
	userIDVal, _ := c.Get("userID")
	uid, ok := userIDVal.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user session"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var input CreateTicketInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cat := strings.ToLower(strings.TrimSpace(input.Category))
	if cat == "" {
		cat = "general"
	}

	ticket := models.SupportTicket{
		SenderName:  user.Name,
		SenderEmail: user.Email,
		UserID:      &uid,
		Category:    cat,
		Subject:     strings.TrimSpace(input.Subject),
		Message:     strings.TrimSpace(input.Message),
		Status:      "open",
		IsPublic:    false,
	}

	if err := config.DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit support ticket"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Support ticket submitted!", "ticket": ticket})
}

<<<<<<< HEAD
// GetMySupportTickets: লগইন করা ইউজার নিজের পাঠানো টিকিট ও অ্যাডমিনের উত্তর দেখবে
=======
// GetMySupportTickets lists support tickets submitted by the signed-in user.
>>>>>>> origin/main
func GetMySupportTickets(c *gin.Context) {
	userID, _ := c.Get("userID")
	var tickets []models.SupportTicket
	if err := config.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch your support tickets"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

<<<<<<< HEAD
// GetAllSupportTickets: অ্যাডমিন পাবলিক হেল্পলাইন ও অভ্যন্তরীণ সব সাপোর্ট টিকিট দেখবে
=======
// GetAllSupportTickets lists all helpline and support requests for admins.
>>>>>>> origin/main
func GetAllSupportTickets(c *gin.Context) {
	var tickets []models.SupportTicket
	query := config.DB.Preload("User").Order("created_at desc")
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch support tickets"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

<<<<<<< HEAD
// UpdateSupportTicket: অ্যাডমিন টিকিটের স্ট্যাটাস আপডেট ও উত্তর দেবে
func UpdateSupportTicket(c *gin.Context) {
	id := c.Param("id")   //http request থেকে টিকিট আইডি নেওয়া
=======
// UpdateSupportTicket changes a ticket's status or reply.
func UpdateSupportTicket(c *gin.Context) {
	id := c.Param("id")   // Extract ticket ID from route parameter
>>>>>>> origin/main
	var ticket models.SupportTicket
	if err := config.DB.First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Support ticket not found"})
		return
	}

	var input UpdateTicketInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != "open" && status != "in_progress" && status != "resolved" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status must be open, in_progress, or resolved"})
		return
	}

	if err := config.DB.Model(&ticket).Updates(map[string]interface{}{
		"status":      status,
		"admin_reply": strings.TrimSpace(input.AdminReply),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update support ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Support ticket updated!", "ticket": ticket})
}
