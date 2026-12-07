package middleware

import (
	"net/http"

	"school-management-backend/internal/config"

	"github.com/gin-gonic/gin"
)

<<<<<<< HEAD
// CORSMiddleware শুধুমাত্র অনুমোদিত ফ্রন্টএন্ড অরিজিনগুলোকে রিকোয়েস্ট পাঠানোর অনুমতি দেয়
=======
// CORSMiddleware allows browser requests from the configured frontend origins.
>>>>>>> origin/main
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

<<<<<<< HEAD
		// অরিজিন কনফিগারের অনুমোদিত তালিকায় আছে কি না চেক করা
=======
>>>>>>> origin/main
		if origin != "" {
			allowed := false
			for _, o := range config.AppConfig.AllowedOrigins {
				if o == origin {
					allowed = true
					break
				}
			}
			if allowed {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Vary", "Origin")
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

<<<<<<< HEAD
		// ব্রাউজারের Preflight (OPTIONS) রিকোয়েস্ট সরাসরি 204 দিয়ে শেষ করা
=======
>>>>>>> origin/main
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
