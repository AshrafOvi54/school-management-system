package models

import (
	"time"
	"gorm.io/gorm"
)

<<<<<<< HEAD
// Notice মডেল
=======
// Notice is an announcement visible to selected user roles.
>>>>>>> origin/main
type Notice struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Title      string         `gorm:"size:200;not null" json:"title"`
	Content    string         `gorm:"type:text;not null" json:"content"`
<<<<<<< HEAD
	TargetRole string         `gorm:"size:20;not null;default:'all'" json:"target_role"` // all, student, teacher
=======
	TargetRole string         `gorm:"size:20;not null;default:'all'" json:"target_role"` // All users, students, or teachers.
>>>>>>> origin/main
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// ResultVerification: রেজাল্ট ভেরিফাই করার জন্য ডিজিটাল রেকর্ড
=======
// ResultVerification stores a hash used to check a student's published result.
>>>>>>> origin/main
type ResultVerification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	StudentID uint      `gorm:"not null" json:"student_id"`
	Student   Student   `gorm:"foreignKey:StudentID" json:"student"`
	ExamID    uint      `gorm:"not null" json:"exam_id"`
	Exam      Exam      `gorm:"foreignKey:ExamID" json:"exam"`
	GPA       string    `gorm:"size:10;not null" json:"gpa"`
	Hash      string    `gorm:"size:64;uniqueIndex;not null" json:"hash"`
	CreatedAt time.Time `json:"created_at"`
}