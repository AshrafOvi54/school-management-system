package routes

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"school-management-backend/internal/config"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func TestProtectedRoutesAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)

	prevSecret := config.AppConfig.JWTSecret
	config.AppConfig.JWTSecret = "test-router-secret"
	defer func() { config.AppConfig.JWTSecret = prevSecret }()

	router := SetupRouter()

<<<<<<< HEAD
	// ১. /api/health পাবলিক ও 200 OK দেবে
=======
>>>>>>> origin/main
	reqHealth := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	wHealth := httptest.NewRecorder()
	router.ServeHTTP(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/health, got %d", wHealth.Code)
	}

<<<<<<< HEAD
	// ২. পুরোনো ওপেন /api/auth/register আর নেই (404)
=======
>>>>>>> origin/main
	reqReg := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"role":"admin"}`))
	wReg := httptest.NewRecorder()
	router.ServeHTTP(wReg, reqReg)
	if wReg.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on removed /api/auth/register, got %d", wReg.Code)
	}

<<<<<<< HEAD
	// ৩. Student টোকেন দিয়ে Admin বা Staff এন্ডপয়েন্টে গেলে 403 Forbidden পাবে
=======
 Forbidden
>>>>>>> origin/main
	studentTok, _ := utils.GenerateToken(10, "student")
	staffAndAdminPaths := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/students"},
		{http.MethodPost, "/api/homework"},
		{http.MethodGet, "/api/admin/admissions"},
		{http.MethodPut, "/api/admin/school-profile"},
		{http.MethodGet, "/api/admin/support/tickets"},
<<<<<<< HEAD
		{http.MethodGet, "/api/admin/teacher-attendance"},
		{http.MethodPost, "/api/admin/routines"},
		{http.MethodGet, "/api/teacher-attendance/my-report"},
=======
>>>>>>> origin/main
	}

	for _, tc := range staffAndAdminPaths {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+studentTok)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s %s with student token: expected 403, got %d", tc.method, tc.path, w.Code)
		}
	}

<<<<<<< HEAD
	// ৪. Teacher টোকেন দিয়ে Student-only /homework/:id/submit বা Admin রাউটে গেলে 403 পাবে
=======
 Forbidden
>>>>>>> origin/main
	teacherTok, _ := utils.GenerateToken(5, "teacher")
	teacherBlocked := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/homework/1/submit"},
		{http.MethodDelete, "/api/admin/students/1"},
		{http.MethodPatch, "/api/admin/admissions/1"},
	}

	for _, tc := range teacherBlocked {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+teacherTok)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s %s with teacher token: expected 403, got %d", tc.method, tc.path, w.Code)
		}
	}
}
