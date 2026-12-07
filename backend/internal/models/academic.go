package models

import (
	"time"

	"gorm.io/gorm"
)

// Class মডেল (যেমন: Class 1 থেকে Class 10, Section A)
type Class struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:50;not null" json:"name"`
	Section   string         `gorm:"size:10;not null" json:"section"`
	RoomNo    string         `gorm:"size:20" json:"room_no"`
	Students  []Student      `gorm:"foreignKey:ClassID" json:"students,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// Student মডেল (ইউজার ও ক্লাসের সাথে ফরেন কি দিয়ে যুক্ত)
=======
// Student stores a student's school and guardian details.
>>>>>>> origin/main
type Student struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"not null;unique" json:"user_id"`
	User          User           `gorm:"foreignKey:UserID" json:"user"`
	ClassID       uint           `gorm:"not null" json:"class_id"`
	Class         Class          `gorm:"foreignKey:ClassID" json:"class"`
	RollNumber    string         `gorm:"size:20;not null" json:"roll_number"`
	GuardianPhone string         `gorm:"size:20;not null" json:"guardian_phone"`
	BloodGroup    string         `gorm:"size:10" json:"blood_group"`
<<<<<<< HEAD
	AvatarURL     string         `gorm:"size:255" json:"avatar_url"` // প্রোফাইল ছবি না থাকলে ফ্রন্টএন্ডে Pseudo Avatar দেখাবে
=======
	AvatarURL     string         `gorm:"size:255" json:"avatar_url"` // The frontend shows the student's initials when no photo is set.
>>>>>>> origin/main
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// TeacherProfile মডেল (শিক্ষকদের প্রোফাইল, পদবি, যোগ্যতা ও পাবলিক শোকেস তথ্য)
=======
// TeacherProfile stores a teacher's qualifications and public profile details.
>>>>>>> origin/main
type TeacherProfile struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	UserID           uint           `gorm:"not null;unique" json:"user_id"`
	User             User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Designation      string         `gorm:"size:100;default:'Assistant Teacher'" json:"designation"`
	Qualification    string         `gorm:"size:150" json:"qualification"`
	SubjectSpecialty string         `gorm:"size:100" json:"subject_specialty"`
	ExperienceYears  int            `gorm:"default:1" json:"experience_years"`
	Phone            string         `gorm:"size:25" json:"phone"`
	Bio              string         `gorm:"type:text" json:"bio"`
	AvatarURL        string         `gorm:"size:255" json:"avatar_url"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
