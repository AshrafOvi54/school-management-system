package models

import (
	"time"
	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Email     string         `gorm:"size:100;unique;not null" json:"email"`
<<<<<<< HEAD
	Password  string         `gorm:"not null" json:"-"` // JSON রেসপন্সে পাসওয়ার্ড গোপন থাকবে
=======
	Password  string         `gorm:"not null" json:"-"` // Excluded from JSON responses for security
>>>>>>> origin/main
	Role      Role           `gorm:"type:varchar(20);not null;default:'student'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}