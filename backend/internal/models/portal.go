package models

import (
	"time"

	"gorm.io/gorm"
)

<<<<<<< HEAD
// FacilityItem স্কুলের সুবিধাগুলোর প্রতিটি আইটেম (ল্যাব, লাইব্রেরি ইত্যাদি)
=======
// FacilityItem describes a facility shown on the school's public profile.
>>>>>>> origin/main
type FacilityItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

<<<<<<< HEAD
// SchoolProfile স্কুলের পাবলিক ওয়েবসাইটের মূল তথ্য, ইতিহাস ও হেল্পলাইন কনফিগারেশন
=======
// SchoolProfile contains the information shown on the school's public page.
>>>>>>> origin/main
type SchoolProfile struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:150;not null" json:"name"`
	Tagline         string         `gorm:"size:255" json:"tagline"`
	EstablishedYear string         `gorm:"size:20" json:"established_year"`
	History         string         `gorm:"type:text" json:"history"`
	Address         string         `gorm:"size:255" json:"address"`
	Phone           string         `gorm:"size:40" json:"phone"`
	Email           string         `gorm:"size:100" json:"email"`
	HelplinePhone   string         `gorm:"size:40" json:"helpline_phone"`
	HelplineHours   string         `gorm:"size:100" json:"helpline_hours"`
	BannerURL       string         `gorm:"size:255" json:"banner_url"`
	Facilities      []FacilityItem `gorm:"type:text;serializer:json" json:"facilities"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

<<<<<<< HEAD
// Homework মডেল (শিক্ষক ওয়েবসাইট থেকে স্টুডেন্টদের জন্য হোমওয়ার্ক দেবেন)
=======
// Homework represents an assignment given to a class.
>>>>>>> origin/main
type Homework struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"size:200;not null" json:"title"`
	Description string         `gorm:"type:text;not null" json:"description"`
	ClassID     uint           `gorm:"not null;index" json:"class_id"`
	Class       Class          `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	SubjectID   uint           `gorm:"not null;index" json:"subject_id"`
	Subject     Subject        `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	TeacherID   uint           `gorm:"not null;index" json:"teacher_id"`
	Teacher     User           `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
<<<<<<< HEAD
	DueDate     string         `gorm:"size:20;not null" json:"due_date"` // YYYY-MM-DD
=======
	DueDate     string         `gorm:"size:20;not null" json:"due_date"` // Use YYYY-MM-DD.
>>>>>>> origin/main
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// HomeworkSubmission স্টুডেন্ট কোন হোমওয়ার্ক শেষ করেছে তার ট্র্যাকিং
=======
// HomeworkSubmission records a student's completion of an assignment.
>>>>>>> origin/main
type HomeworkSubmission struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	HomeworkID  uint      `gorm:"not null;uniqueIndex:idx_hw_student" json:"homework_id"`
	StudentID   uint      `gorm:"not null;uniqueIndex:idx_hw_student" json:"student_id"`
	Student     Student   `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Note        string    `gorm:"type:text" json:"note"`
	Status      string    `gorm:"size:20;not null;default:'completed'" json:"status"`
	SubmittedAt time.Time `json:"submitted_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

<<<<<<< HEAD
// AdmissionRequest পাবলিক ওয়েবসাইট থেকে নতুন স্টুডেন্ট ভর্তির আবেদন
=======
// AdmissionRequest stores an application submitted through the public site.
>>>>>>> origin/main
type AdmissionRequest struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	StudentName    string         `gorm:"size:120;not null" json:"student_name"`
	Email          string         `gorm:"size:120;not null" json:"email"`
	DesiredClassID uint           `gorm:"not null" json:"desired_class_id"`
	DesiredClass   Class          `gorm:"foreignKey:DesiredClassID" json:"desired_class,omitempty"`
	GuardianPhone  string         `gorm:"size:25;not null" json:"guardian_phone"`
	BloodGroup     string         `gorm:"size:10" json:"blood_group"`
	PreviousSchool string         `gorm:"size:150" json:"previous_school"`
<<<<<<< HEAD
	Status         string         `gorm:"size:20;not null;default:'pending'" json:"status"` // pending, approved, rejected
=======
	Status         string         `gorm:"size:20;not null;default:'pending'" json:"status"` // Pending, approved, or rejected.
>>>>>>> origin/main
	AdminNote      string         `gorm:"type:text" json:"admin_note"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// SupportTicket হেল্পলাইন ও অভ্যন্তরীণ সাপোর্ট টিকিট সিস্টেম
=======
// SupportTicket stores a help request from a visitor or signed-in user.
>>>>>>> origin/main
type SupportTicket struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	SenderName  string         `gorm:"size:120;not null" json:"sender_name"`
	SenderEmail string         `gorm:"size:120;not null" json:"sender_email"`
	SenderPhone string         `gorm:"size:30" json:"sender_phone"`
<<<<<<< HEAD
	UserID      *uint          `gorm:"index" json:"user_id"` // লগইন করা ইউজার হলে তার আইডি থাকবে
	User        *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category    string         `gorm:"size:50;not null;default:'general'" json:"category"` // admission, academic, technical, general
	Subject     string         `gorm:"size:200;not null" json:"subject"`
	Message     string         `gorm:"type:text;not null" json:"message"`
	Status      string         `gorm:"size:20;not null;default:'open'" json:"status"` // open, in_progress, resolved
=======
	UserID      *uint          `gorm:"index" json:"user_id"` // Set when the sender is signed in.
	User        *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category    string         `gorm:"size:50;not null;default:'general'" json:"category"` // Admission, academic, technical, or general.
	Subject     string         `gorm:"size:200;not null" json:"subject"`
	Message     string         `gorm:"type:text;not null" json:"message"`
	Status      string         `gorm:"size:20;not null;default:'open'" json:"status"` // Open, in progress, or resolved.
>>>>>>> origin/main
	AdminReply  string         `gorm:"type:text" json:"admin_reply"`
	IsPublic    bool           `gorm:"default:false" json:"is_public"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
<<<<<<< HEAD

// ClassRoutine মডেল (অ্যাডমিন প্রতিটি ক্লাসের সাপ্তাহিক রুটিন/টাইমটেবিল তৈরি করবেন)
type ClassRoutine struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ClassID   uint           `gorm:"not null;index" json:"class_id"`
	Class     Class          `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	SubjectID uint           `gorm:"not null" json:"subject_id"`
	Subject   Subject        `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	TeacherID *uint          `gorm:"index" json:"teacher_id"`
	Teacher   *User          `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	DayOfWeek string         `gorm:"size:20;not null" json:"day_of_week"` // Sunday, Monday, Tuesday, Wednesday, Thursday, Saturday
	StartTime string         `gorm:"size:20;not null" json:"start_time"`  // যেমন: "09:00 AM"
	EndTime   string         `gorm:"size:20;not null" json:"end_time"`    // যেমন: "09:45 AM"
	RoomNo    string         `gorm:"size:30" json:"room_no"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
=======
>>>>>>> origin/main
