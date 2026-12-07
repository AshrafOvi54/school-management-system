package models

import (
	"time"

	"gorm.io/gorm"
)

// AttendanceStatus is one of the supported attendance states.
type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "present"
	StatusAbsent  AttendanceStatus = "absent"
	StatusLate    AttendanceStatus = "late"
)

// IsValidStatus reports whether a status is supported.
func IsValidStatus(status AttendanceStatus) bool {
	return status == StatusPresent || status == StatusAbsent || status == StatusLate
}

// Attendance stores one student's attendance for a school day.
type Attendance struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	StudentID uint             `gorm:"not null;uniqueIndex:idx_student_date" json:"student_id"` // A student can have only one record per date.
	Student   Student          `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Date      string           `gorm:"type:date;not null;uniqueIndex:idx_student_date" json:"date"` // Use YYYY-MM-DD.
	Status    AttendanceStatus `gorm:"type:varchar(10);not null" json:"status"`                     // Present, absent, or late.
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
}
