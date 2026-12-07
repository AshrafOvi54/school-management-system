package handlers

import (
	"net/http"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// LoginInput লগইন রিকোয়েস্টের ইনপুট স্ট্রাকচার
type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// ChangePasswordInput পাসওয়ার্ড পরিবর্তনের ইনপুট স্ট্রাকচার
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

// Login Handler: ইমেইল ও পাসওয়ার্ড যাচাই করে সিকিউর JWT টোকেন রিটার্ন করে।
// (নিরাপত্তার কারণে পাবলিক admin/teacher রেজিস্ট্রেশন বন্ধ করা হয়েছে।)
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	// ১. ডাটাবেজ থেকে ইউজার খুঁজে বের করা
	var user models.User
	if err := config.DB.Where("LOWER(email) = ?", email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// ২. bcrypt দিয়ে পাসওয়ার্ড মেলানো
	if !utils.CheckPasswordHash(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// ৩. ২৪ ঘণ্টার JWT টোকেন তৈরি করা
	token, err := utils.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate authentication token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// GetMe Handler: বর্তমানে লগইন করা ইউজারের প্রোফাইল ও স্টুডেন্ট তথ্য (যদি থাকে) রিটার্ন করে
func GetMe(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	response := gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	}

	// যদি স্টুডেন্ট হয় তবে তার ক্লাস ও রোল ইনফোও সাথে পাঠানো
	if user.Role == models.RoleStudent {
		var student models.Student
		if err := config.DB.Preload("Class").Where("user_id = ?", user.ID).First(&student).Error; err == nil {
			response["student"] = student
		}
	}

	c.JSON(http.StatusOK, response)
}

// ChangePassword Handler: লগইন করা ইউজার নিজের বর্তমান পাসওয়ার্ড দিয়ে নতুন পাসওয়ার্ড সেট করতে পারবে
func ChangePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// পুরোনো পাসওয়ার্ড সঠিক কি না যাচাই
	if !utils.CheckPasswordHash(input.CurrentPassword, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Current password is incorrect"})
		return
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash new password"})
		return
	}

	if err := config.DB.Model(&user).Update("password", hashedPassword).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}
