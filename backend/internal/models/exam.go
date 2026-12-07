package models

import (
	"time"

	"gorm.io/gorm"
)

<<<<<<< HEAD
// Subject মডেল (নির্দিষ্ট ক্লাসের অধীনে বিষয় ও ঐচ্ছিক শিক্ষক অ্যাসাইনমেন্ট)
=======
// Subject belongs to a class and may be assigned to a teacher.
>>>>>>> origin/main
type Subject struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ClassID   uint           `gorm:"not null" json:"class_id"`
	Class     Class          `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	TeacherID *uint          `gorm:"index" json:"teacher_id"`
	Teacher   *User          `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
<<<<<<< HEAD
	Name      string         `gorm:"size:100;not null" json:"name"` // যেমন: "Mathematics"
	Code      string         `gorm:"size:20;not null" json:"code"`  // যেমন: "MATH101"
=======
	Name      string         `gorm:"size:100;not null" json:"name"` // For example, "Mathematics".
	Code      string         `gorm:"size:20;not null" json:"code"`  // For example, "MATH101".
>>>>>>> origin/main
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// Exam মডেল (যেমন: Annual Final Examination 2026)
=======
// Exam represents an exam session, such as the annual final.
>>>>>>> origin/main
type Exam struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Term      string         `gorm:"size:50" json:"term"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

<<<<<<< HEAD
// Mark মডেল (প্রতিটি পরীক্ষার বিষয়ের নম্বর ও গ্রেড)
=======
// Mark stores a student's score and calculated grade for one subject.
>>>>>>> origin/main
type Mark struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	ExamID        uint           `gorm:"not null;uniqueIndex:idx_exam_student_sub" json:"exam_id"`
	Exam          Exam           `gorm:"foreignKey:ExamID" json:"exam,omitempty"`
	StudentID     uint           `gorm:"not null;uniqueIndex:idx_exam_student_sub" json:"student_id"`
	Student       Student        `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	SubjectID     uint           `gorm:"not null;uniqueIndex:idx_exam_student_sub" json:"subject_id"`
	Subject       Subject        `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	MarksObtained float64        `gorm:"type:decimal(5,2);not null" json:"marks_obtained"`
	Grade         string         `gorm:"size:5;not null" json:"grade"`
	GradePoint    float64        `gorm:"type:decimal(3,2);not null" json:"grade_point"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
