package routes

import (
	"go-user-auth-api/internal/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	// Health check route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Go Auth API Running",
		})
	})

	// Auth routes
	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/request-otp", auth.RequestOTP)
		authRoutes.POST("/verify-otp", auth.VerifyOTP)
	}
}
