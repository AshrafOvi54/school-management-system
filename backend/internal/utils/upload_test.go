package utils

import "testing"

func TestValidateImageUpload(t *testing.T) {
<<<<<<< HEAD
	// বৈধ PNG ফাইল হেডার বাইটস
=======
>>>>>>> origin/main
	validPNG := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
	ext, err := ValidateImageUpload("avatar.png", 1024, validPNG)
	if err != nil || ext != ".png" {
		t.Fatalf("expected valid .png, got ext=%s err=%v", ext, err)
	}

<<<<<<< HEAD
	// স্পুফড ফাইল (এক্সটেনশন .png কিন্তু ভেতরে সাধারণ টেক্সট/স্ক্রিপ্ট)
=======
>>>>>>> origin/main
	spoofed := []byte("<html><script>alert(1)</script></html>")
	if _, err := ValidateImageUpload("evil.png", int64(len(spoofed)), spoofed); err == nil {
		t.Fatal("expected error for spoofed image bytes")
	}

<<<<<<< HEAD
	// অবৈধ এক্সটেনশন (.exe)
=======
>>>>>>> origin/main
	if _, err := ValidateImageUpload("malware.exe", 1024, validPNG); err == nil {
		t.Fatal("expected error for disallowed extension")
	}

<<<<<<< HEAD
	// ৩ মেগাবাইটের বেশি ফাইল
=======
>>>>>>> origin/main
	if _, err := ValidateImageUpload("huge.png", MaxUploadSizeBytes+1, validPNG); err == nil {
		t.Fatal("expected error for oversized image")
	}
}
