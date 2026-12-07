package models

import (
	"time"

	"gorm.io/gorm"
)

// AttendanceStatus স্টুডেন্ট ও শিক্ষকের হাজিরার অবস্থা নির্দেশ করে
type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "present"
	StatusAbsent  AttendanceStatus = "absent"
	StatusLate    AttendanceStatus = "late"
)

// IsValidStatus ইনপুট স্ট্যাটাসটি অনুমোদিত কিনা তা যাচাই করে
func IsValidStatus(status AttendanceStatus) bool {
	return status == StatusPresent || status == StatusAbsent || status == StatusLate
}

// Attendance মডেল (প্রতিদিন একজন স্টুডেন্টের জন্য একটিমাত্র হাজিরা রেকর্ড থাকবে)
type Attendance struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	StudentID uint             `gorm:"not null;uniqueIndex:idx_student_date" json:"student_id"` // একই স্টুডেন্ট একই দিনে ২ বার ঢুকবে না
	Student   Student          `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Date      string           `gorm:"type:date;not null;uniqueIndex:idx_student_date" json:"date"` // ফরম্যাট: YYYY-MM-DD
	Status    AttendanceStatus `gorm:"type:varchar(10);not null" json:"status"`                     // present, absent, late
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
}

// TeacherAttendance মডেল (অ্যাডমিন প্রতিদিন শিক্ষকদের হাজিরা নেবেন)
type TeacherAttendance struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	TeacherID uint             `gorm:"not null;uniqueIndex:idx_teacher_date" json:"teacher_id"`
	Teacher   User             `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Date      string           `gorm:"type:date;not null;uniqueIndex:idx_teacher_date" json:"date"` // ফরম্যাট: YYYY-MM-DD
	Status    AttendanceStatus `gorm:"type:varchar(10);not null" json:"status"`                     // present, absent, late
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
}
