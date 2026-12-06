package models

import (
	"time"

	"gorm.io/gorm"
)

// FacilityItem describes a facility shown on the school's public profile.
type FacilityItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// SchoolProfile contains the information shown on the school's public page.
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

// Homework represents an assignment given to a class.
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
	DueDate     string         `gorm:"size:20;not null" json:"due_date"` // Use YYYY-MM-DD.
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// HomeworkSubmission records a student's completion of an assignment.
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

// AdmissionRequest stores an application submitted through the public site.
type AdmissionRequest struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	StudentName    string         `gorm:"size:120;not null" json:"student_name"`
	Email          string         `gorm:"size:120;not null" json:"email"`
	DesiredClassID uint           `gorm:"not null" json:"desired_class_id"`
	DesiredClass   Class          `gorm:"foreignKey:DesiredClassID" json:"desired_class,omitempty"`
	GuardianPhone  string         `gorm:"size:25;not null" json:"guardian_phone"`
	BloodGroup     string         `gorm:"size:10" json:"blood_group"`
	PreviousSchool string         `gorm:"size:150" json:"previous_school"`
	Status         string         `gorm:"size:20;not null;default:'pending'" json:"status"` // Pending, approved, or rejected.
	AdminNote      string         `gorm:"type:text" json:"admin_note"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// SupportTicket stores a help request from a visitor or signed-in user.
type SupportTicket struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	SenderName  string         `gorm:"size:120;not null" json:"sender_name"`
	SenderEmail string         `gorm:"size:120;not null" json:"sender_email"`
	SenderPhone string         `gorm:"size:30" json:"sender_phone"`
	UserID      *uint          `gorm:"index" json:"user_id"` // Set when the sender is signed in.
	User        *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category    string         `gorm:"size:50;not null;default:'general'" json:"category"` // Admission, academic, technical, or general.
	Subject     string         `gorm:"size:200;not null" json:"subject"`
	Message     string         `gorm:"type:text;not null" json:"message"`
	Status      string         `gorm:"size:20;not null;default:'open'" json:"status"` // Open, in progress, or resolved.
	AdminReply  string         `gorm:"type:text" json:"admin_reply"`
	IsPublic    bool           `gorm:"default:false" json:"is_public"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
