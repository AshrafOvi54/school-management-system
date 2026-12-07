package handlers

import (
	"net/http"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

<<<<<<< HEAD
// LoginInput লগইন রিকোয়েস্টের ইনপুট স্ট্রাকচার
=======
// LoginInput contains the credentials submitted at sign-in.
>>>>>>> origin/main
type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

<<<<<<< HEAD
// ChangePasswordInput পাসওয়ার্ড পরিবর্তনের ইনপুট স্ট্রাকচার
=======
// ChangePasswordInput contains the current and new passwords.
>>>>>>> origin/main
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

<<<<<<< HEAD
// Login Handler: ইমেইল ও পাসওয়ার্ড যাচাই করে সিকিউর JWT টোকেন রিটার্ন করে।
// (নিরাপত্তার কারণে পাবলিক admin/teacher রেজিস্ট্রেশন বন্ধ করা হয়েছে।)
=======
// Login checks the user's credentials and returns a signed token.
>>>>>>> origin/main
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

<<<<<<< HEAD
	// ১. ডাটাবেজ থেকে ইউজার খুঁজে বের করা
=======
>>>>>>> origin/main
	var user models.User
	if err := config.DB.Where("LOWER(email) = ?", email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

<<<<<<< HEAD
	// ২. bcrypt দিয়ে পাসওয়ার্ড মেলানো
=======
>>>>>>> origin/main
	if !utils.CheckPasswordHash(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

<<<<<<< HEAD
	// ৩. ২৪ ঘণ্টার JWT টোকেন তৈরি করা
=======
>>>>>>> origin/main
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

<<<<<<< HEAD
// GetMe Handler: বর্তমানে লগইন করা ইউজারের প্রোফাইল ও স্টুডেন্ট তথ্য (যদি থাকে) রিটার্ন করে
=======
// GetMe returns the signed-in user's profile and, for students, their class details.
>>>>>>> origin/main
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

<<<<<<< HEAD
	// যদি স্টুডেন্ট হয় তবে তার ক্লাস ও রোল ইনফোও সাথে পাঠানো
=======
>>>>>>> origin/main
	if user.Role == models.RoleStudent {
		var student models.Student
		if err := config.DB.Preload("Class").Where("user_id = ?", user.ID).First(&student).Error; err == nil {
			response["student"] = student
		}
	}

	c.JSON(http.StatusOK, response)
}

<<<<<<< HEAD
// ChangePassword Handler: লগইন করা ইউজার নিজের বর্তমান পাসওয়ার্ড দিয়ে নতুন পাসওয়ার্ড সেট করতে পারবে
=======
// ChangePassword updates the signed-in user's password.
>>>>>>> origin/main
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

<<<<<<< HEAD
	// পুরোনো পাসওয়ার্ড সঠিক কি না যাচাই
=======
>>>>>>> origin/main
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
