package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"school-management-backend/internal/config"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddlewareAndRoleGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)

	prev := config.AppConfig.JWTSecret
	config.AppConfig.JWTSecret = "test-middleware-secret"
	defer func() { config.AppConfig.JWTSecret = prev }()

	r := gin.New()
	r.GET("/admin-only", AuthMiddleware(), RoleGuard("admin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

<<<<<<< HEAD
	// ১. টোকেন ছাড়া রিকোয়েস্ট -> 401
=======
>>>>>>> origin/main
	req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

<<<<<<< HEAD
	// ২. alg=none (Unsigned) টোকেন -> 401 (সিকিউরিটি চেক)
=======
>>>>>>> origin/main
	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, &utils.JWTClaims{
		UserID: 1,
		Role:   "admin",
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	reqNone := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqNone.Header.Set("Authorization", "Bearer "+noneToken)
	wNone := httptest.NewRecorder()
	r.ServeHTTP(wNone, reqNone)
	if wNone.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for alg=none token, got %d", wNone.Code)
	}

<<<<<<< HEAD
	// ৩. Student টোকেন দিয়ে Admin রাউটে প্রবেশ -> 403 Forbidden
=======
>>>>>>> origin/main
	studentTok, _ := utils.GenerateToken(7, "student")
	reqStu := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqStu.Header.Set("Authorization", "Bearer "+studentTok)
	wStu := httptest.NewRecorder()
	r.ServeHTTP(wStu, reqStu)
	if wStu.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for student on admin route, got %d", wStu.Code)
	}

<<<<<<< HEAD
	// ৪. বৈধ Admin টোকেন -> 200 OK
=======
>>>>>>> origin/main
	adminTok, _ := utils.GenerateToken(1, "admin")
	reqAdm := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	reqAdm.Header.Set("Authorization", "Bearer "+adminTok)
	wAdm := httptest.NewRecorder()
	r.ServeHTTP(wAdm, reqAdm)
	if wAdm.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid admin, got %d", wAdm.Code)
	}
}
