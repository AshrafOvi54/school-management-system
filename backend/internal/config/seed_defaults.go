package config

import (
	"fmt"
	"log"

	"school-management-backend/internal/models"
)

<<<<<<< HEAD
// EnsureDefaultSchoolData সার্ভার চালুর সময় Class 1 থেকে Class 10 এবং ডিফল্ট SchoolProfile নিশ্চিত করে।
// কোনো ক্লাসে স্টুডেন্ট বা টিচার না থাকলেও Pseudo/Placeholder হিসেবে ক্লাসগুলো সবসময় উপস্থিত থাকবে।
=======
// EnsureDefaultSchoolData creates the default classes and school profile when needed.
>>>>>>> origin/main
func EnsureDefaultSchoolData() {
	if DB == nil {
		return
	}

<<<<<<< HEAD
	// ১. Class 1 থেকে Class 10 পর্যন্ত আইডেম্পোটেন্টভাবে তৈরি (আগে থাকলে ডুপ্লিকেট হবে না)
=======
>>>>>>> origin/main
	for grade := 1; grade <= 10; grade++ {
		className := fmt.Sprintf("Class %d", grade)
		roomNo := fmt.Sprintf("Room %d01", grade)

		var existing models.Class
		err := DB.Where("name = ? AND section = ?", className, "A").First(&existing).Error
		if err != nil {
			cls := models.Class{
				Name:    className,
				Section: "A",
				RoomNo:  roomNo,
			}
			if createErr := DB.Create(&cls).Error; createErr != nil {
				log.Printf("Warning: could not create default %s: %v", className, createErr)
			}
		}
	}

<<<<<<< HEAD
	// ২. SchoolProfile না থাকলে ডিফল্ট প্রোফাইল তৈরি (Admin পরে ড্যাশবোর্ড থেকে এডিট করতে পারবে)
=======
>>>>>>> origin/main
	var count int64
	DB.Model(&models.SchoolProfile{}).Count(&count)
	if count == 0 {
		defaultProfile := models.SchoolProfile{
			Name:            "Sunrise Model High School",
			Tagline:         "Empowering Young Minds from Class 1 to Class 10 with Modern Academic Excellence",
			EstablishedYear: "1998",
			History:         "Founded in 1998, Sunrise Model High School has been a trusted center of disciplined education, science innovation, and co-curricular excellence. Our dedicated faculty mentors students across Classes 1 to 10 with digital attendance, transparent grading, and continuous parent engagement.",
			Address:         "24 Academic Road, Dhanmondi, Dhaka 1209",
			Phone:           "+880 1700-112233",
			Email:           "info@sunriseschool.edu.bd",
			HelplinePhone:   "+880 1700-998877",
			HelplineHours:   "Sun - Thu: 8:00 AM - 4:00 PM",
			BannerURL:       "",
			Facilities: []models.FacilityItem{
				{Title: "Modern Science Labs", Description: "Well-equipped Physics, Chemistry & Biology laboratories for hands-on experiments.", Icon: "FlaskConical"},
				{Title: "Computer & ICT Lab", Description: "High-speed internet and modern workstations for practical coding & digital literacy.", Icon: "Monitor"},
				{Title: "Rich Academic Library", Description: "Over 8,000 curated textbooks, storybooks, and quiet reading zones.", Icon: "BookOpen"},
				{Title: "Smart Classrooms", Description: "Interactive projectors, ventilated rooms, and structured Class 1–10 sections.", Icon: "School"},
				{Title: "Sports & Playground", Description: "Dedicated outdoor playground for annual sports, football, cricket, and athletics.", Icon: "Trophy"},
				{Title: "Parent Helpline & Alerts", Description: "Instant absence notifications, online homework tracking, and dedicated helpline.", Icon: "PhoneCall"},
			},
		}
		if err := DB.Create(&defaultProfile).Error; err != nil {
			log.Printf("Warning: could not seed default SchoolProfile: %v", err)
		}
	}

<<<<<<< HEAD
	log.Println("✅ Default Class 1–10 & SchoolProfile verified!")
=======
	log.Println("Default classes and school profile are ready.")
>>>>>>> origin/main
}
