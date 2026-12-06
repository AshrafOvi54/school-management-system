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

// SendAbsenceAlertsAsync sends absence notifications in the background.
func SendAbsenceAlertsAsync(absentStudents []AbsentStudentInfo) {
	go func() {
		for _, s := range absentStudents {
			time.Sleep(1 * time.Second)
			fmt.Printf("SMS sent to guardian (%s): 'Dear Guardian, student %s (Roll: %s) was ABSENT on %s.'\n",
				s.GuardianPhone, s.Name, s.RollNumber, s.Date)
		}
	}()
}