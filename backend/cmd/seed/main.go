package main

import (
	"fmt"
	"log"
	"time"

	"school-management-backend/internal/config"
	"school-management-backend/internal/models"
	"school-management-backend/internal/utils"

	"github.com/joho/godotenv"
	"gorm.io/gorm/clause"
)

func main() {
	_ = godotenv.Load()
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Configuration Error: %v", err)
	}
	config.ConnectDB()

<<<<<<< HEAD
	fmt.Println("🌱 Seeding realistic academic demo data...")

	// ০. Class 1-10 ও Default SchoolProfile নিশ্চিত করা
	config.EnsureDefaultSchoolData()

	// ১. পাসওয়ার্ড হ্যাশ তৈরি
=======
	fmt.Println("Seeding demo data...")

	config.EnsureDefaultSchoolData()

>>>>>>> origin/main
	adminHash, _ := utils.HashPassword("secretpassword")
	teacherHash, _ := utils.HashPassword("teacherpass123")
	studentHash, _ := utils.HashPassword("studentpass123")

<<<<<<< HEAD
	// ২. অ্যাডমিন তৈরি (যদি না থাকে)
=======
>>>>>>> origin/main
	admin := models.User{
		Name:     "Headmaster Rahim Uddin",
		Email:    "admin@school.com",
		Password: adminHash,
		Role:     models.RoleAdmin,
	}
	config.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&admin)

<<<<<<< HEAD
	// ৩. শিক্ষক তৈরি + তাদের প্রোফাইল ডিটেইলস সেভ করা
=======
>>>>>>> origin/main
	teachersSeed := []struct {
		name, email, designation, qual, subject, phone, bio string
		exp                                                 int
	}{
		{
			name: "Professor Kamal Uddin", email: "kamal@school.com",
			designation: "Senior Science Instructor", qual: "M.Sc in Physics, Dhaka University",
			subject: "Physics & Mathematics", phone: "01712345678",
			bio: "Passionate educator with over 12 years of experience preparing students for board excellence.", exp: 12,
		},
		{
			name: "Ms. Farhana Yasmin", email: "farhana@school.com",
			designation: "Assistant Professor (English & ICT)", qual: "M.A. in English Literature, Jahangirnagar University",
			subject: "English & ICT", phone: "01812345678",
			bio: "Dedicated to interactive language learning and digital literacy across Classes 6 to 10.", exp: 8,
		},
	}

	var firstTeacherID uint
	for _, ts := range teachersSeed {
		u := models.User{Name: ts.name, Email: ts.email, Password: teacherHash, Role: models.RoleTeacher}
		config.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&u)

		var existingUser models.User
		if err := config.DB.Where("email = ?", ts.email).First(&existingUser).Error; err == nil {
			if firstTeacherID == 0 {
				firstTeacherID = existingUser.ID
			}
			prof := models.TeacherProfile{
				UserID:           existingUser.ID,
				Designation:      ts.designation,
				Qualification:    ts.qual,
				SubjectSpecialty: ts.subject,
				ExperienceYears:  ts.exp,
				Phone:            ts.phone,
				Bio:              ts.bio,
			}
			config.DB.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"designation", "qualification", "subject_specialty", "experience_years", "phone", "bio"}),
			}).Create(&prof)
		}
	}

<<<<<<< HEAD
	// ৪. ডিফল্ট ক্লাসগুলো খুঁজে নেওয়া (Class 10 - A, Class 9 - A ইত্যাদি)
=======
>>>>>>> origin/main
	var class10A, class9A models.Class
	config.DB.Where("name = ? AND section = ?", "Class 10", "A").First(&class10A)
	config.DB.Where("name = ? AND section = ?", "Class 9", "A").First(&class9A)

	class10B := models.Class{Name: "Class 10", Section: "B", RoomNo: "Room 1002"}
	if err := config.DB.Where("name = ? AND section = ?", "Class 10", "B").First(&class10B).Error; err != nil {
		config.DB.Create(&class10B)
	}

<<<<<<< HEAD
	// ৫. বিষয় (Subjects) তৈরি
=======
>>>>>>> origin/main
	subjects := []models.Subject{
		{ClassID: class10A.ID, TeacherID: &firstTeacherID, Name: "General Mathematics", Code: "MATH101"},
		{ClassID: class10A.ID, Name: "English for Today", Code: "ENG101"},
		{ClassID: class10A.ID, TeacherID: &firstTeacherID, Name: "Physics", Code: "PHY101"},
		{ClassID: class10A.ID, Name: "Bangla First Paper", Code: "BAN101"},
		{ClassID: class10A.ID, Name: "Information & Comm. Tech", Code: "ICT101"},
	}
	for _, s := range subjects {
		var existSub models.Subject
		if err := config.DB.Where("class_id = ? AND code = ?", s.ClassID, s.Code).First(&existSub).Error; err != nil {
			config.DB.Create(&s)
		}
	}

<<<<<<< HEAD
	// ৬. পরীক্ষা (Exam) তৈরি
=======
>>>>>>> origin/main
	var exam models.Exam
	if err := config.DB.Where("name = ?", "Annual Final Examination 2026").First(&exam).Error; err != nil {
		exam = models.Exam{Name: "Annual Final Examination 2026", Term: "Final"}
		config.DB.Create(&exam)
	}

<<<<<<< HEAD
	// ৭. বাস্তবসম্মত ৫ জন স্টুডেন্ট তৈরি
=======
>>>>>>> origin/main
	studentsData := []struct {
		name, email, roll, phone, blood string
		classID                         uint
	}{
		{"Karim Ahmed", "karim@school.com", "101", "01711223344", "A+", class10A.ID},
		{"Shakib Al Hasan", "shakib@school.com", "102", "01811223344", "B+", class10A.ID},
		{"Nusrat Jahan", "nusrat@school.com", "103", "01911223344", "O+", class10A.ID},
		{"Tanvir Hossain", "tanvir@school.com", "201", "01611223344", "AB+", class10B.ID},
		{"Ayesha Siddiqua", "ayesha@school.com", "301", "01511223344", "O+", class9A.ID},
	}

	var karimStudent models.Student
	for _, s := range studentsData {
		u := models.User{Name: s.name, Email: s.email, Password: studentHash, Role: models.RoleStudent}
		config.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&u)

		var existingUser models.User
		if err := config.DB.Where("email = ?", s.email).First(&existingUser).Error; err == nil {
			var existingSt models.Student
			if err := config.DB.Where("user_id = ?", existingUser.ID).First(&existingSt).Error; err != nil {
				existingSt = models.Student{
					UserID:        existingUser.ID,
					ClassID:       s.classID,
					RollNumber:    s.roll,
					GuardianPhone: s.phone,
					BloodGroup:    s.blood,
				}
				config.DB.Create(&existingSt)
			}
			if s.email == "karim@school.com" {
				karimStudent = existingSt
			}
		}
	}

<<<<<<< HEAD
	// ৮. করিমের জন্য বাস্তবসম্মত নম্বর ও গ্রেড দেওয়া
=======
>>>>>>> origin/main
	var class10Subjects []models.Subject
	config.DB.Where("class_id = ?", class10A.ID).Order("id asc").Find(&class10Subjects)
	sampleMarks := []float64{88.0, 74.5, 68.0, 82.0, 92.5}

	if karimStudent.ID > 0 && len(class10Subjects) >= 5 {
		totalPoints := 0.0
		for i := 0; i < 5; i++ {
			grade, pt := utils.CalculateGrade(sampleMarks[i])
			totalPoints += pt
			mark := models.Mark{
				ExamID:        exam.ID,
				StudentID:     karimStudent.ID,
				SubjectID:     class10Subjects[i].ID,
				MarksObtained: sampleMarks[i],
				Grade:         grade,
				GradePoint:    pt,
			}
			config.DB.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "exam_id"}, {Name: "student_id"}, {Name: "subject_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"marks_obtained", "grade", "grade_point"}),
			}).Create(&mark)
		}

<<<<<<< HEAD
		// ৯. জিপিএ ও ডিজিটাল সিল সেভ করা
=======
>>>>>>> origin/main
		finalGPA := totalPoints / 5.0
		hash, err := utils.GenerateVerificationHash(karimStudent.ID, exam.ID, finalGPA)
		if err != nil {
			log.Fatalf("Failed to generate verification hash: %v", err)
		}
		gpaStr := fmt.Sprintf("%.2f", finalGPA)

		var verifyRec models.ResultVerification
		if err := config.DB.Where("student_id = ? AND exam_id = ?", karimStudent.ID, exam.ID).First(&verifyRec).Error; err != nil {
			config.DB.Create(&models.ResultVerification{
				StudentID: karimStudent.ID,
				ExamID:    exam.ID,
				GPA:       gpaStr,
				Hash:      hash,
			})
		} else {
			config.DB.Model(&verifyRec).Updates(models.ResultVerification{GPA: gpaStr, Hash: hash})
		}

<<<<<<< HEAD
		fmt.Printf("🎯 Karim's Official GPA: %s\n", gpaStr)
		fmt.Printf("🔐 Karim's Verification Hash: %s\n", hash)
	}

	// ১০. হাজিরা ইনপুট
=======
		fmt.Printf("Karim's official GPA: %s\n", gpaStr)
		fmt.Printf("Karim's verification hash: %s\n", hash)
	}

>>>>>>> origin/main
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	dayBefore := time.Now().AddDate(0, 0, -2).Format("2006-01-02")

	if karimStudent.ID > 0 {
		attRecords := []models.Attendance{
			{StudentID: karimStudent.ID, Date: today, Status: models.StatusPresent},
			{StudentID: karimStudent.ID, Date: yesterday, Status: models.StatusPresent},
			{StudentID: karimStudent.ID, Date: dayBefore, Status: models.StatusPresent},
		}
		for _, a := range attRecords {
			config.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&a)
		}
	}

<<<<<<< HEAD
	// ১১. নোটিশ ও স্যাম্পল হোমওয়ার্ক
=======
>>>>>>> origin/main
	notices := []models.Notice{
		{Title: "Annual Sports Competition 2026", Content: "The annual sports competition will be held next Sunday at the main school stadium.", TargetRole: "all"},
		{Title: "Admit Card Distribution", Content: "All students are requested to collect their annual exam admit cards from their class teachers.", TargetRole: "student"},
		{Title: "Monthly Faculty & Staff Meeting", Content: "Urgent meeting on upcoming semester syllabus review at 2:00 PM in the Conference Hall.", TargetRole: "teacher"},
	}
	for _, n := range notices {
		var existN models.Notice
		if err := config.DB.Where("title = ?", n.Title).First(&existN).Error; err != nil {
			config.DB.Create(&n)
		}
	}

	if firstTeacherID > 0 && len(class10Subjects) > 0 {
		var hwCount int64
		config.DB.Model(&models.Homework{}).Count(&hwCount)
		if hwCount == 0 {
			config.DB.Create(&models.Homework{
				Title:       "Trigonometry Practice Sheet (Ch. 9)",
				Description: "Solve exercises 1 to 12 from Chapter 9 and bring your notebook for review.",
				ClassID:     class10A.ID,
				SubjectID:   class10Subjects[0].ID,
				TeacherID:   firstTeacherID,
				DueDate:     time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
			})
		}
<<<<<<< HEAD

		// ১২. স্যাম্পল ক্লাস রুটিন
		var routineCount int64
		config.DB.Model(&models.ClassRoutine{}).Count(&routineCount)
		if routineCount == 0 && len(class10Subjects) >= 3 {
			sampleRoutines := []models.ClassRoutine{
				{ClassID: class10A.ID, SubjectID: class10Subjects[0].ID, TeacherID: &firstTeacherID, DayOfWeek: "Sunday", StartTime: "09:00 AM", EndTime: "09:45 AM", RoomNo: class10A.RoomNo},
				{ClassID: class10A.ID, SubjectID: class10Subjects[1].ID, DayOfWeek: "Sunday", StartTime: "10:00 AM", EndTime: "10:45 AM", RoomNo: class10A.RoomNo},
				{ClassID: class10A.ID, SubjectID: class10Subjects[2].ID, TeacherID: &firstTeacherID, DayOfWeek: "Monday", StartTime: "09:00 AM", EndTime: "09:45 AM", RoomNo: class10A.RoomNo},
			}
			for _, rt := range sampleRoutines {
				config.DB.Create(&rt)
			}
		}
	}

	fmt.Println("✅ All demo data seeded successfully!")
=======
	}

	fmt.Println("Demo data seeded successfully.")
>>>>>>> origin/main
}
