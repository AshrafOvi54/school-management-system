package utils

import (
	"testing"

	"school-management-backend/internal/config"
)

func TestCalculateGrade(t *testing.T) {
	tests := []struct {
		marks         float64
		expectedGrade string
		expectedPoint float64
	}{
		{95, "A+", 5.00},
		{80, "A+", 5.00},
		{74.5, "A", 4.00},
		{65, "A-", 3.50},
		{55, "B", 3.00},
		{45, "C", 2.00},
		{33, "D", 1.00},
		{32.9, "F", 0.00},
	}

	for _, tc := range tests {
		grade, point := CalculateGrade(tc.marks)
		if grade != tc.expectedGrade || point != tc.expectedPoint {
			t.Errorf("marks=%.2f: got (%s, %.2f), want (%s, %.2f)",
				tc.marks, grade, point, tc.expectedGrade, tc.expectedPoint)
		}
	}
}

func TestGenerateVerificationHash(t *testing.T) {
<<<<<<< HEAD
	// টেস্টের জন্য সিক্রেট কনফিগার করা
=======
>>>>>>> origin/main
	prev := config.AppConfig.ResultSecretKey
	config.AppConfig.ResultSecretKey = "test-result-secret"
	defer func() { config.AppConfig.ResultSecretKey = prev }()

	h1, err := GenerateVerificationHash(1, 1, 4.50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(h1) != 64 {
		t.Fatalf("expected 64-char sha256 hex, got len=%d", len(h1))
	}

<<<<<<< HEAD
	// একই ইনপুটে একই হ্যাশ হতে হবে
=======
>>>>>>> origin/main
	h2, _ := GenerateVerificationHash(1, 1, 4.50)
	if h1 != h2 {
		t.Fatalf("hash should be deterministic: %s != %s", h1, h2)
	}

<<<<<<< HEAD
	// জিপিএ সামান্য বদলালেই হ্যাশ সম্পূর্ণ বদলে যাবে (Tamper Detection)
=======
>>>>>>> origin/main
	h3, _ := GenerateVerificationHash(1, 1, 4.51)
	if h1 == h3 {
		t.Fatal("hash did not change when GPA changed")
	}

<<<<<<< HEAD
	// সিক্রেট না থাকলে ফ্যাটাল ক্র্যাশ না করে error রিটার্ন করবে
=======
>>>>>>> origin/main
	config.AppConfig.ResultSecretKey = ""
	t.Setenv("RESULT_SECRET_KEY", "")
	if _, err := GenerateVerificationHash(1, 1, 4.50); err == nil {
		t.Fatal("expected error when RESULT_SECRET_KEY is missing")
	}
}
