package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type CreateSubjectInput struct {
	ClassID   uint   `json:"class_id" binding:"required"`
	TeacherID *uint  `json:"teacher_id"`
	Name      string `json:"name" binding:"required"`
	Code      string `json:"code" binding:"required"`
}

type CreateExamInput struct {
	Name string `json:"name" binding:"required"`
	Term string `json:"term"`
}

type MarkEntryInput struct {
	ExamID        uint    `json:"exam_id" binding:"required"`
	StudentID     uint    `json:"student_id" binding:"required"`
	SubjectID     uint    `json:"subject_id" binding:"required"`
	MarksObtained float64 `json:"marks_obtained" binding:"required,min=0,max=100"`
}

<<<<<<< HEAD
// CreateSubject: নতুন বিষয় তৈরি (ঐচ্ছিক শিক্ষক অ্যাসাইনমেন্ট সহ)
=======
// CreateSubject adds a subject and optionally assigns a teacher.
>>>>>>> origin/main
func CreateSubject(c *gin.Context) {
	var input CreateSubjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class not found with given class_id"})
		return
	}

	if input.TeacherID != nil && *input.TeacherID > 0 {
		var teacher models.User
		if err := config.DB.Where("id = ? AND role = ?", *input.TeacherID, models.RoleTeacher).First(&teacher).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Assigned teacher not found"})
			return
		}
	} else {
		input.TeacherID = nil
	}

	subject := models.Subject{
		ClassID:   input.ClassID,
		TeacherID: input.TeacherID,
		Name:      strings.TrimSpace(input.Name),
		Code:      strings.ToUpper(strings.TrimSpace(input.Code)),
	}

	if err := config.DB.Create(&subject).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create subject"})
		return
	}

	config.DB.Preload("Class").Preload("Teacher").First(&subject, subject.ID)
	c.JSON(http.StatusCreated, gin.H{"message": "Subject created successfully!", "subject": subject})
}

<<<<<<< HEAD
// UpdateSubject: অ্যাডমিন বিষয়ের তথ্য বা শিক্ষক আপডেট করবে
=======
// UpdateSubject changes a subject's details or assigned teacher.
>>>>>>> origin/main
func UpdateSubject(c *gin.Context) {
	id := c.Param("id")
	var subject models.Subject
	if err := config.DB.First(&subject, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subject not found"})
		return
	}

	var input CreateSubjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var class models.Class
	if err := config.DB.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Class not found"})
		return
	}

	var teacherID *uint
	if input.TeacherID != nil && *input.TeacherID > 0 {
		var teacher models.User
		if err := config.DB.Where("id = ? AND role = ?", *input.TeacherID, models.RoleTeacher).First(&teacher).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Assigned teacher not found"})
			return
		}
		teacherID = input.TeacherID
	}

	if err := config.DB.Model(&subject).Updates(map[string]interface{}{
		"class_id":   input.ClassID,
		"teacher_id": teacherID,
		"name":       strings.TrimSpace(input.Name),
		"code":       strings.ToUpper(strings.TrimSpace(input.Code)),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update subject"})
		return
	}

	config.DB.Preload("Class").Preload("Teacher").First(&subject, subject.ID)
	c.JSON(http.StatusOK, gin.H{"message": "Subject updated successfully!", "subject": subject})
}

<<<<<<< HEAD
// DeleteSubject: অ্যাডমিন বিষয় ডিলিট করবে
=======
// DeleteSubject removes a subject from the school.
>>>>>>> origin/main
func DeleteSubject(c *gin.Context) {
	id := c.Param("id")
	var subject models.Subject
	if err := config.DB.First(&subject, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subject not found"})
		return
	}

	if err := config.DB.Delete(&subject).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete subject"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Subject deleted successfully!"})
}

<<<<<<< HEAD
// CreateExam: নতুন পরীক্ষা তৈরি
=======
// CreateExam adds an exam session.
>>>>>>> origin/main
func CreateExam(c *gin.Context) {
	var input CreateExamInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exam := models.Exam{
		Name: strings.TrimSpace(input.Name),
		Term: strings.TrimSpace(input.Term),
	}

	if err := config.DB.Create(&exam).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create exam"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Exam created successfully!", "exam": exam})
}

<<<<<<< HEAD
// UpdateExam: পরীক্ষার নাম/টার্ম আপডেট
=======
// UpdateExam changes an exam's name or term.
>>>>>>> origin/main
func UpdateExam(c *gin.Context) {
	id := c.Param("id")
	var exam models.Exam
	if err := config.DB.First(&exam, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Exam not found"})
		return
	}

	var input CreateExamInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&exam).Updates(models.Exam{
		Name: strings.TrimSpace(input.Name),
		Term: strings.TrimSpace(input.Term),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update exam"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Exam updated successfully!", "exam": exam})
}

<<<<<<< HEAD
// DeleteExam: পরীক্ষা ডিলিট
=======
// DeleteExam removes an exam session from the school.
>>>>>>> origin/main
func DeleteExam(c *gin.Context) {
	id := c.Param("id")
	var exam models.Exam
	if err := config.DB.First(&exam, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Exam not found"})
		return
	}

	if err := config.DB.Delete(&exam).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete exam"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Exam deleted successfully!"})
}

<<<<<<< HEAD
// SubmitMarks: শিক্ষক বা অ্যাডমিন নম্বর ইনপুট দেবে (অটো গ্রেড ক্যালকুলেশন সহ)
=======
// SubmitMarks records student scores and calculates their grades.
>>>>>>> origin/main
func SubmitMarks(c *gin.Context) {
	var input MarkEntryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grade, point := utils.CalculateGrade(input.MarksObtained)

	mark := models.Mark{
		ExamID:        input.ExamID,
		StudentID:     input.StudentID,
		SubjectID:     input.SubjectID,
		MarksObtained: input.MarksObtained,
		Grade:         grade,
		GradePoint:    point,
	}

	err := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "exam_id"}, {Name: "student_id"}, {Name: "subject_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"marks_obtained", "grade", "grade_point", "updated_at"}),
	}).Create(&mark).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save mark"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Marks recorded successfully!",
		"mark":    mark,
	})
}

func calculateExamGPA(marks []models.Mark) (float64, bool) {
	totalPoints := 0.0
	hasFailed := false
	for _, m := range marks {
		if m.Grade == "F" {
			hasFailed = true
		}
		totalPoints += m.GradePoint
	}

	gpa := 0.0
	if !hasFailed && len(marks) > 0 {
		gpa = totalPoints / float64(len(marks))
	}
	return gpa, hasFailed
}

<<<<<<< HEAD
// GetStudentReportCard: সম্পূর্ণ রেজাল্ট শিট, জিপিএ ও ডিজিটাল ভেরিফিকেশন হ্যাশ রিটার্ন করে (IDOR-সেফ)
=======
// GetStudentReportCard returns a student's marks, GPA, and verification hash.
>>>>>>> origin/main
func GetStudentReportCard(c *gin.Context) {
	studentIDParam := c.Param("student_id")
	examIDParam := c.Param("exam_id")

	var student models.Student
	if err := config.DB.Preload("User").Preload("Class").First(&student, studentIDParam).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	userRole, _ := c.Get("userRole")
	userID, _ := c.Get("userID")
	if roleStr, ok := userRole.(string); ok && roleStr == string(models.RoleStudent) {
		if uid, ok := userID.(uint); !ok || student.UserID != uid {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own report card"})
			return
		}
	}

	var marks []models.Mark
	if err := config.DB.Preload("Subject").
		Where("student_id = ? AND exam_id = ?", student.ID, examIDParam).
		Find(&marks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch marks"})
		return
	}

	if len(marks) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No marks found for this exam"})
		return
	}

	gpa, hasFailed := calculateExamGPA(marks)

	verificationHash, err := utils.GenerateVerificationHash(student.ID, marks[0].ExamID, gpa)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate verification signature"})
		return
	}
	gpaStr := fmt.Sprintf("%.2f", gpa)

	var verifyRec models.ResultVerification
	if err := config.DB.Where("student_id = ? AND exam_id = ?", student.ID, marks[0].ExamID).First(&verifyRec).Error; err != nil {
		if createErr := config.DB.Create(&models.ResultVerification{
			StudentID: student.ID,
			ExamID:    marks[0].ExamID,
			GPA:       gpaStr,
			Hash:      verificationHash,
		}).Error; createErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store verification record"})
			return
		}
	} else if verifyRec.Hash != verificationHash || verifyRec.GPA != gpaStr {
		if updateErr := config.DB.Model(&verifyRec).Updates(models.ResultVerification{
			GPA:  gpaStr,
			Hash: verificationHash,
		}).Error; updateErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update verification record"})
			return
		}
	}

	baseURL := config.AppConfig.AppURL
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	c.JSON(http.StatusOK, gin.H{
		"student_info": gin.H{
			"id":          student.ID,
			"name":        student.User.Name,
			"roll_number": student.RollNumber,
			"class":       student.Class.Name + " - " + student.Class.Section,
		},
		"results":           marks,
		"gpa":               gpaStr,
		"status":            map[bool]string{true: "FAILED", false: "PASSED"}[hasFailed],
		"verification_hash": verificationHash,
		"verify_url":        fmt.Sprintf("%s/api/public/verify-result/%s", baseURL, verificationHash),
	})
}

<<<<<<< HEAD
// VerifyResultPublicly: পাবলিক হ্যাশ যাচাই ও টেম্পারিং ক্রস-চেক
=======
// VerifyResultPublicly checks a result hash against the saved record.
>>>>>>> origin/main
func VerifyResultPublicly(c *gin.Context) {
	hash := strings.TrimSpace(c.Param("hash"))

	var record models.ResultVerification
	err := config.DB.
		Preload("Student.User").
		Preload("Student.Class").
		Preload("Exam").
		Where("hash = ?", hash).
		First(&record).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"verified": false,
			"status":   "INVALID / FORGED RESULT",
			"message":  "No authentic academic record found with this cryptographic hash!",
		})
		return
	}

	parsedGPA, parseErr := strconv.ParseFloat(record.GPA, 64)
	if parseErr != nil {
		c.JSON(http.StatusConflict, gin.H{
			"verified": false,
			"status":   "TAMPERED RECORD",
			"message":  "Stored GPA format is corrupted.",
		})
		return
	}

	expectedHash, hashErr := utils.GenerateVerificationHash(record.StudentID, record.ExamID, parsedGPA)
	if hashErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Verification service error"})
		return
	}

	if expectedHash != record.Hash {
		c.JSON(http.StatusConflict, gin.H{
			"verified": false,
			"status":   "TAMPERED / INVALID RESULT",
			"message":  "Cryptographic signature mismatch detected!",
		})
		return
	}

	var marks []models.Mark
	if err := config.DB.Where("student_id = ? AND exam_id = ?", record.StudentID, record.ExamID).Find(&marks).Error; err == nil && len(marks) > 0 {
		liveGPA, _ := calculateExamGPA(marks)
		if fmt.Sprintf("%.2f", liveGPA) != record.GPA {
			c.JSON(http.StatusConflict, gin.H{
				"verified": false,
				"status":   "OUTDATED / MISMATCHED RESULT",
				"message":  "Marks were modified after this verification certificate was issued.",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"verified":     true,
		"status":       "AUTHENTIC & VERIFIED",
		"issuer":       "Official School Academic Board",
		"student_name": record.Student.User.Name,
		"roll_number":  record.Student.RollNumber,
		"class":        record.Student.Class.Name + " - " + record.Student.Class.Section,
		"exam_name":    record.Exam.Name,
		"official_gpa": record.GPA,
		"certified_at": record.CreatedAt.Format("2006-01-02 15:04:05"),
	})
}

<<<<<<< HEAD
// GetSubjects: সব বিষয়ের তালিকা দেখাবে
=======
// GetSubjects lists the school's subjects.
>>>>>>> origin/main
func GetSubjects(c *gin.Context) {
	var subjects []models.Subject
	classID := c.Query("class_id")
	query := config.DB.Preload("Class").Preload("Teacher")
	if classID != "" {
		query = query.Where("class_id = ?", classID)
	}
	if err := query.Order("id asc").Find(&subjects).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch subjects"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"subjects": subjects})
}

<<<<<<< HEAD
// GetExams: সব পরীক্ষার তালিকা দেখাবে
=======
// GetExams lists the school's exam sessions.
>>>>>>> origin/main
func GetExams(c *gin.Context) {
	var exams []models.Exam
	if err := config.DB.Order("id desc").Find(&exams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch exams"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"exams": exams})
}
