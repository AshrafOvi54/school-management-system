package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"school-management-backend/internal/config"
	"school-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

<<<<<<< HEAD
// AuthMiddleware রিকোয়েস্ট হেডারে বৈধ HMAC-SHA256 JWT টোকেন আছে কি না যাচাই করে
=======
// AuthMiddleware checks the request's bearer token and stores the user claims.
>>>>>>> origin/main
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

<<<<<<< HEAD
		// "Bearer <token>" ফরম্যাট থেকে শুধু টোকেন আলাদা করা
=======
>>>>>>> origin/main
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format (Bearer required)"})
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		secret := config.AppConfig.JWTSecret
		if secret == "" {
			secret = os.Getenv("JWT_SECRET")
		}
		if secret == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Server authentication is not configured"})
			c.Abort()
			return
		}

		claims := &utils.JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
<<<<<<< HEAD
			// নিরাপত্তা: টোকেনের সাইনিং অ্যালগরিদম অবশ্যই HMAC (HS256 ইত্যাদি) হতে হবে, অন্যথায় অ্যালগরিদম-সুইচিং আক্রমণ ঠেকাতে রিজেক্ট করা হবে
=======
>>>>>>> origin/main
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

<<<<<<< HEAD
		// পরবর্তী হ্যান্ডলারগুলোতে ব্যবহারের জন্য ইউজার আইডি ও রোল Gin Context-এ সেভ করা
=======
>>>>>>> origin/main
		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)

		c.Next()
	}
}

<<<<<<< HEAD
// RoleGuard নির্দিষ্ট রোলের ইউজার ছাড়া বাকিদের অ্যাক্সেস আটকে দেয় (RBAC)
=======
// RoleGuard allows a request only when its user has one of the listed roles.
>>>>>>> origin/main
func RoleGuard(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Role not found in token"})
			c.Abort()
			return
		}

		userRole, ok := roleVal.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"error": "Invalid role claim"})
			c.Abort()
			return
		}

		for _, r := range allowedRoles {
			if r == userRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to access this resource"})
		c.Abort()
	}
}
