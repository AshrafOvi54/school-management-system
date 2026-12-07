package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword পাসওয়ার্ডকে সিকিউর হ্যাশে রূপান্তর করে (Cost: 10)
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash ইনপুট পাসওয়ার্ড ও ডাটাবেজের হ্যাশ মিলিয়ে দেখে
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}