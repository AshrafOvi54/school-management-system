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
// CreateClassInput নতুন ক্লাস তৈরির বা আপডেটের ইনপুট
=======
// CreateClassInput contains the fields used to create or update a class.
>>>>>>> origin/main
type CreateClassInput struct {
	Name    string `json:"name" binding:"required"`
	Section string `json:"section" binding:"required"`
	RoomNo  string `json:"room_no"`
}

<<<<<<< HEAD
// CreateStudentInput নতুন স্টুডেন্ট ভর্তির ইনপুট
=======
// CreateStudentInput contains the details needed to enroll a student.
>>>>>>> origin/main
type CreateStudentInput struct {
	Name          string `json:"name" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required,min=6"`
	ClassID       uint   `json:"class_id" binding:"required"`
	RollNumber    string `json:"roll_number" binding:"required"`
	GuardianPhone string `json:"guardian_phone" binding:"required"`
	BloodGroup    string `json:"blood_group"`
	AvatarURL     string `json:"avatar_url"`
}

<<<<<<< HEAD
// UpdateStudentInput স্টুডেন্টের তথ্য আপডেট করার ইনপুট
=======
// UpdateStudentInput contains the student details that can be changed.
>>>>>>> origin/main
type UpdateStudentInput struct {
	Name          string `json:"name" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	ClassID       uint   `json:"class_id" binding:"required"`
	RollNumber    string `json:"roll_number" binding:"required"`
	GuardianPhone string `json:"guardian_phone" binding:"required"`
	BloodGroup    string `json:"blood_group"`
	AvatarURL     string `json:"avatar_url"`
}

<<<<<<< HEAD
// CreateTeacherInput নতুন শিক্ষক নিয়োগ ও প্রোফাইল তৈরির ইনপুট
=======
// CreateTeacherInput contains the details needed to create a teacher profile.
>>>>>>> origin/main
type CreateTeacherInput struct {
	Name             string `json:"name" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=6"`
	Designation      string `json:"designation"`
	Qualification    string `json:"qualification"`
	SubjectSpecialty string `json:"subject_specialty"`
	ExperienceYears  int    `json:"experience_years"`
	Phone            string `json:"phone"`
	Bio              string `json:"bio"`
	AvatarURL        string `json:"avatar_url"`
}

<<<<<<< HEAD
// UpdateTeacherInput শিক্ষকের তথ্য ও প্রোফাইল আপডেটের ইনপুট
=======
// UpdateTeacherInput contains the teacher details that can be changed.
>>>>>>> origin/main
type UpdateTeacherInput struct {
	Name             string `json:"name" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Designation      string `json:"designation"`
	Qualification    string `json:"qualification"`
	SubjectSpecialty string `json:"subject_specialty"`
	ExperienceYears  int    `json:"experience_years"`
	Phone            string `json:"phone"`
	Bio              string `json:"bio"`
	AvatarURL        string `json:"avatar_url"`
}

<<<<<<< HEAD
// SchoolProfileInput স্কুল প্রোফাইল আপডেট করার ইনপুট
=======
// SchoolProfileInput contains the school details administrators can update.
>>>>>>> origin/main
type SchoolProfileInput struct {
	Name            string                `json:"name" binding:"required"`
	Tagline         string                `json:"tagline"`
	EstablishedYear string                `json:"established_year"`
	History         string                `json:"history"`
	Address         string                `json:"address"`
	Phone           string                `json:"phone"`
	Email           string                `json:"email"`
	HelplinePhone   string                `json:"helpline_phone"`
	HelplineHours   string                `json:"helpline_hours"`
	BannerURL       string                `json:"banner_url"`
	Facilities      []models.FacilityItem `json:"facilities"`
}

<<<<<<< HEAD
// CreateClass: অ্যাডমিন নতুন একাডেমিক ক্লাস তৈরি করবে
=======
// CreateClass adds a class to the school.
>>>>>>> origin/main
func CreateClass(c *gin.Context) {
	var input CreateClassInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	class := models.Class{
		Name:    strings.TrimSpace(input.Name),
		Section: strings.TrimSpace(input.Section),
		RoomNo:  strings.TrimSpace(input.RoomNo),
	}

	if err := config.DB.Create(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create class"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Class created successfully!",
		"class":   class,
	})
}

<<<<<<< HEAD
// GetClasses: সব ক্লাসের তালিকা (প্রতিটি ক্লাসে কতজন স্টুডেন্ট আছে তা সহ) দেখাবে
=======
// GetClasses lists the classes with their current student counts.
>>>>>>> origin/main
func GetClasses(c *gin.Context) {
	var classes []models.Class
	if err := config.DB.Order("id asc").Find(&classes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch classes"})
		return
	}

	type classCountRow struct {
		ClassID uint
		Total   int64
	}
	var countRows []classCountRow
	config.DB.Model(&models.Student{}).Select("class_id, COUNT(*) as total").Group("class_id").Scan(&countRows)

	countMap := make(map[uint]int64, len(countRows))
	for _, r := range countRows {
		countMap[r.ClassID] = r.Total
	}

	result := make([]gin.H, 0, len(classes))
	for _, cls := range classes {
		result = append(result, gin.H{
			"id":            cls.ID,
			"name":          cls.Name,
			"section":       cls.Section,
			"room_no":       cls.RoomNo,
			"student_count": countMap[cls.ID],
			"created_at":    cls.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"classes": result})
}

<<<<<<< HEAD
// UpdateClass: অ্যাডমিন ক্লাসের নাম, সেকশন বা রুম নম্বর আপডেট করবে
=======
// UpdateClass changes a class's name, section, or room.
>>>>>>> origin/main
func UpdateClass(c *gin.Context) {
	id := c.Param("id")
	var class models.Class
	if err := config.DB.First(&class, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Class not found"})
		return
	}

	var input CreateClassInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&class).Updates(models.Class{
		Name:    strings.TrimSpace(input.Name),
		Section: strings.TrimSpace(input.Section),
		RoomNo:  strings.TrimSpace(input.RoomNo),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update class"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Class updated successfully!", "class": class})
}

<<<<<<< HEAD
// DeleteClass: ক্লাসে কোনো স্টুডেন্ট না থাকলে অ্যাডমিন ক্লাস ডিলিট করতে পারবে
=======
// DeleteClass removes a class when no students are enrolled.
>>>>>>> origin/main
func DeleteClass(c *gin.Context) {
	id := c.Param("id")
	var class models.Class
	if err := config.DB.First(&class, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Class not found"})
		return
	}

	var enrolledCount int64
	config.DB.Model(&models.Student{}).Where("class_id = ?", class.ID).Count(&enrolledCount)
	if enrolledCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete class with enrolled students; move or remove students first"})
		return
	}

	if err := config.DB.Delete(&class).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete class"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Class deleted successfully!"})
}

<<<<<<< HEAD
// CreateStudent: অ্যাডমিন নতুন স্টুডেন্ট ভর্তি করাবে (ACID Transaction সহ)
=======
// CreateStudent enrolls a student and creates their account in one transaction.
>>>>>>> origin/main
func CreateStudent(c *gin.Context) {
	var input CreateStudentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class not found with given class_id"})
		return
	}

	var existing models.User
	if err := config.DB.Where("LOWER(email) = ?", email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start database transaction"})
		return
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	user := models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Password: hashedPassword,
		Role:     models.RoleStudent,
	}
	if err := tx.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already exists or failed to create user"})
		return
	}

	student := models.Student{
		UserID:        user.ID,
		ClassID:       input.ClassID,
		RollNumber:    strings.TrimSpace(input.RollNumber),
		GuardianPhone: strings.TrimSpace(input.GuardianPhone),
		BloodGroup:    strings.TrimSpace(input.BloodGroup),
		AvatarURL:     strings.TrimSpace(input.AvatarURL),
	}
	if err := tx.Create(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create student profile"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit student enrollment"})
		return
	}
	committed = true

	c.JSON(http.StatusCreated, gin.H{
		"message": "Student registered successfully!",
		"student": gin.H{
			"student_id":     student.ID,
			"name":           user.Name,
			"email":          user.Email,
			"roll_number":    student.RollNumber,
			"class":          class.Name + " - " + class.Section,
			"guardian_phone": student.GuardianPhone,
			"avatar_url":     student.AvatarURL,
		},
	})
}

<<<<<<< HEAD
// GetStudents: স্টাফরা ক্লাস ও সার্চ ফিল্টার সহ স্টুডেন্ট ডিরেক্টরি দেখতে পারবে
=======
// GetStudents lists students, with optional class and search filters.
>>>>>>> origin/main
func GetStudents(c *gin.Context) {
	var students []models.Student
	query := config.DB.Preload("User").Preload("Class")

	if classID := strings.TrimSpace(c.Query("class_id")); classID != "" {
		query = query.Where("students.class_id = ?", classID)
	}

	if search := strings.TrimSpace(c.Query("search")); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		query = query.Joins("JOIN users ON users.id = students.user_id").
			Where("LOWER(users.name) LIKE ? OR LOWER(users.email) LIKE ? OR LOWER(students.roll_number) LIKE ?", pattern, pattern, pattern)
	}

	if err := query.Order("students.id asc").Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch students"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"students": students})
}

<<<<<<< HEAD
// UpdateStudent: অ্যাডমিন স্টুডেন্টের নাম, ইমেইল, ক্লাস, রোল, ফোন ও ছবি আপডেট করবে
=======
// UpdateStudent changes a student's profile and class details.
>>>>>>> origin/main
func UpdateStudent(c *gin.Context) {
	id := c.Param("id")
	var student models.Student
	if err := config.DB.Preload("User").First(&student, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	var input UpdateStudentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target class not found"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	var duplicate models.User
	if err := config.DB.Where("LOWER(email) = ? AND id <> ?", email, student.UserID).First(&duplicate).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already in use by another account"})
		return
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	if err := tx.Model(&models.User{}).Where("id = ?", student.UserID).Updates(map[string]interface{}{
		"name":  strings.TrimSpace(input.Name),
		"email": email,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update student user info"})
		return
	}

	if err := tx.Model(&student).Updates(map[string]interface{}{
		"class_id":       input.ClassID,
		"roll_number":    strings.TrimSpace(input.RollNumber),
		"guardian_phone": strings.TrimSpace(input.GuardianPhone),
		"blood_group":    strings.TrimSpace(input.BloodGroup),
		"avatar_url":     strings.TrimSpace(input.AvatarURL),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update student details"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save student updates"})
		return
	}
	committed = true

	config.DB.Preload("User").Preload("Class").First(&student, id)
	c.JSON(http.StatusOK, gin.H{"message": "Student updated successfully!", "student": student})
}

<<<<<<< HEAD
// DeleteStudent: অ্যাডমিন স্টুডেন্ট এবং তার ইউজার অ্যাকাউন্ট ডিলিট করবে
=======
// DeleteStudent removes a student's profile and user account.
>>>>>>> origin/main
func DeleteStudent(c *gin.Context) {
	id := c.Param("id")
	var student models.Student
	if err := config.DB.First(&student, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	if err := tx.Delete(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete student"})
		return
	}
	if err := tx.Delete(&models.User{}, student.UserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete student user account"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit deletion"})
		return
	}
	committed = true

	c.JSON(http.StatusOK, gin.H{"message": "Student removed successfully!"})
}

<<<<<<< HEAD
// CreateTeacher: অ্যাডমিন নতুন শিক্ষক অ্যাকাউন্ট ও প্রোফাইল একসাথে তৈরি করবে
=======
// CreateTeacher creates a teacher account and profile together.
>>>>>>> origin/main
func CreateTeacher(c *gin.Context) {
	var input CreateTeacherInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	var existing models.User
	if err := config.DB.Where("LOWER(email) = ?", email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	designation := strings.TrimSpace(input.Designation)
	if designation == "" {
		designation = "Assistant Teacher"
	}
	exp := input.ExperienceYears
	if exp < 0 {
		exp = 0
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	teacher := models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Password: hashedPassword,
		Role:     models.RoleTeacher,
	}
	if err := tx.Create(&teacher).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	profile := models.TeacherProfile{
		UserID:           teacher.ID,
		Designation:      designation,
		Qualification:    strings.TrimSpace(input.Qualification),
		SubjectSpecialty: strings.TrimSpace(input.SubjectSpecialty),
		ExperienceYears:  exp,
		Phone:            strings.TrimSpace(input.Phone),
		Bio:              strings.TrimSpace(input.Bio),
		AvatarURL:        strings.TrimSpace(input.AvatarURL),
	}
	if err := tx.Create(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create teacher profile"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit teacher account"})
		return
	}
	committed = true

	c.JSON(http.StatusCreated, gin.H{
		"message": "Teacher account created successfully!",
		"teacher": gin.H{
			"id":                teacher.ID,
			"name":              teacher.Name,
			"email":             teacher.Email,
			"role":              teacher.Role,
			"designation":       profile.Designation,
			"qualification":     profile.Qualification,
			"subject_specialty": profile.SubjectSpecialty,
			"experience_years":  profile.ExperienceYears,
			"phone":             profile.Phone,
			"bio":               profile.Bio,
			"avatar_url":        profile.AvatarURL,
		},
	})
}

<<<<<<< HEAD
// GetTeachers: সব শিক্ষকের তালিকা তাদের প্রোফাইল ডিটেইলস সহ দেখাবে
=======
// GetTeachers lists teachers with their profile details.
>>>>>>> origin/main
func GetTeachers(c *gin.Context) {
	var teachers []models.User
	query := config.DB.Where("role = ?", models.RoleTeacher)

	if search := strings.TrimSpace(c.Query("search")); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", pattern, pattern)
	}

	if err := query.Order("id asc").Find(&teachers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch teachers"})
		return
	}

	var profiles []models.TeacherProfile
	config.DB.Find(&profiles)
	profileMap := make(map[uint]models.TeacherProfile, len(profiles))
	for _, p := range profiles {
		profileMap[p.UserID] = p
	}

	result := make([]gin.H, 0, len(teachers))
	for _, t := range teachers {
		p := profileMap[t.ID]
		designation := p.Designation
		if designation == "" {
			designation = "Assistant Teacher"
		}
		result = append(result, gin.H{
			"id":                t.ID,
			"name":              t.Name,
			"email":             t.Email,
			"role":              t.Role,
			"designation":       designation,
			"qualification":     p.Qualification,
			"subject_specialty": p.SubjectSpecialty,
			"experience_years":  p.ExperienceYears,
			"phone":             p.Phone,
			"bio":               p.Bio,
			"avatar_url":        p.AvatarURL,
		})
	}

	c.JSON(http.StatusOK, gin.H{"teachers": result})
}

<<<<<<< HEAD
// UpdateTeacher: অ্যাডমিন শিক্ষকের নাম, ইমেইল এবং প্রোফাইল তথ্য আপডেট করবে
=======
// UpdateTeacher changes a teacher's account and profile details.
>>>>>>> origin/main
func UpdateTeacher(c *gin.Context) {
	id := c.Param("id")
	var teacher models.User
	if err := config.DB.Where("id = ? AND role = ?", id, models.RoleTeacher).First(&teacher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
		return
	}

	var input UpdateTeacherInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	var duplicate models.User
	if err := config.DB.Where("LOWER(email) = ? AND id <> ?", email, teacher.ID).First(&duplicate).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already in use"})
		return
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	if err := tx.Model(&teacher).Updates(map[string]interface{}{
		"name":  strings.TrimSpace(input.Name),
		"email": email,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update teacher user"})
		return
	}

	var profile models.TeacherProfile
	if err := tx.Where("user_id = ?", teacher.ID).First(&profile).Error; err != nil {
		profile = models.TeacherProfile{
			UserID:           teacher.ID,
			Designation:      strings.TrimSpace(input.Designation),
			Qualification:    strings.TrimSpace(input.Qualification),
			SubjectSpecialty: strings.TrimSpace(input.SubjectSpecialty),
			ExperienceYears:  input.ExperienceYears,
			Phone:            strings.TrimSpace(input.Phone),
			Bio:              strings.TrimSpace(input.Bio),
			AvatarURL:        strings.TrimSpace(input.AvatarURL),
		}
		if err := tx.Create(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create teacher profile"})
			return
		}
	} else {
		if err := tx.Model(&profile).Updates(map[string]interface{}{
			"designation":       strings.TrimSpace(input.Designation),
			"qualification":     strings.TrimSpace(input.Qualification),
			"subject_specialty": strings.TrimSpace(input.SubjectSpecialty),
			"experience_years":  input.ExperienceYears,
			"phone":             strings.TrimSpace(input.Phone),
			"bio":               strings.TrimSpace(input.Bio),
			"avatar_url":        strings.TrimSpace(input.AvatarURL),
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update teacher profile"})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit teacher update"})
		return
	}
	committed = true

	c.JSON(http.StatusOK, gin.H{"message": "Teacher updated successfully!"})
}

<<<<<<< HEAD
// DeleteTeacher: অ্যাডমিন শিক্ষক অ্যাকাউন্ট ও প্রোফাইল ডিলিট করবে
=======
// DeleteTeacher removes a teacher's account and profile.
>>>>>>> origin/main
func DeleteTeacher(c *gin.Context) {
	id := c.Param("id")
	var teacher models.User
	if err := config.DB.Where("id = ? AND role = ?", id, models.RoleTeacher).First(&teacher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
		return
	}

	tx := config.DB.Begin()
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	tx.Where("user_id = ?", teacher.ID).Delete(&models.TeacherProfile{})
	if err := tx.Delete(&teacher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete teacher"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit teacher deletion"})
		return
	}
	committed = true

	c.JSON(http.StatusOK, gin.H{"message": "Teacher removed successfully!"})
}

<<<<<<< HEAD
// GetSchoolProfile: স্কুলের বর্তমান প্রোফাইল ও সেটিংস রিটার্ন করে
=======
// GetSchoolProfile returns the school's public details and settings.
>>>>>>> origin/main
func GetSchoolProfile(c *gin.Context) {
	var profile models.SchoolProfile
	if err := config.DB.First(&profile).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "School profile not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"school": profile})
}

<<<<<<< HEAD
// UpdateSchoolProfile: অ্যাডমিন স্কুলের নাম, ইতিহাস, ছবি, হেল্পলাইন ও সুবিধাসমূহ আপডেট করবে
=======
// UpdateSchoolProfile saves changes to the school's details and facilities.
>>>>>>> origin/main
func UpdateSchoolProfile(c *gin.Context) {
	var input SchoolProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var profile models.SchoolProfile
	if err := config.DB.First(&profile).Error; err != nil {
		profile = models.SchoolProfile{}
	}

	profile.Name = strings.TrimSpace(input.Name)
	profile.Tagline = strings.TrimSpace(input.Tagline)
	profile.EstablishedYear = strings.TrimSpace(input.EstablishedYear)
	profile.History = strings.TrimSpace(input.History)
	profile.Address = strings.TrimSpace(input.Address)
	profile.Phone = strings.TrimSpace(input.Phone)
	profile.Email = strings.TrimSpace(input.Email)
	profile.HelplinePhone = strings.TrimSpace(input.HelplinePhone)
	profile.HelplineHours = strings.TrimSpace(input.HelplineHours)
	profile.BannerURL = strings.TrimSpace(input.BannerURL)
	if input.Facilities != nil {
		profile.Facilities = input.Facilities
	}

	if profile.ID == 0 {
		if err := config.DB.Create(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create school profile"})
			return
		}
	} else {
		if err := config.DB.Save(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update school profile"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "School profile updated successfully!", "school": profile})
}
