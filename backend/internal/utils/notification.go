package utils

import (
	"fmt"
	"time"
)

type AbsentStudentInfo struct {
	Name          string
	RollNumber    string
	GuardianPhone string
	Date          string
}

<<<<<<< HEAD
// SendAbsenceAlertsAsync এটি একটি ব্যাকগ্রাউন্ড Goroutine-এ রান হবে
func SendAbsenceAlertsAsync(absentStudents []AbsentStudentInfo) {
	go func() {
		for _, s := range absentStudents {
			// সিমুলেশন: মেসেজ বা ইমেইল গেটওয়েতে পাঠাতে ২ সেকেন্ড সময় লাগে
=======
// SendAbsenceAlertsAsync sends absence notifications in the background.
func SendAbsenceAlertsAsync(absentStudents []AbsentStudentInfo) {
	go func() {
		for _, s := range absentStudents {
>>>>>>> origin/main
			time.Sleep(1 * time.Second)
			fmt.Printf("SMS sent to guardian (%s): 'Dear Guardian, student %s (Roll: %s) was ABSENT on %s.'\n",
				s.GuardianPhone, s.Name, s.RollNumber, s.Date)
		}
	}()
}