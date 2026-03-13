package auth

import (
	"fmt"
	"net/http"

	"go-user-auth-api/internal/otp"
	"go-user-auth-api/utils"

	"github.com/gin-gonic/gin"
)

// RequestOTP handles OTP request
func RequestOTP(c *gin.Context) {

	var req OTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}

	// send OTP using service layer
	otpCode, err := SendOTP(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to send OTP",
		})
		return
	}

	// print OTP in terminal (for development only)
	fmt.Println("OTP for", req.Email, ":", otpCode)

	c.JSON(http.StatusOK, gin.H{
		"message": "OTP sent successfully",
	})
}

// VerifyOTP verifies OTP and returns JWT
func VerifyOTP(c *gin.Context) {

	var req OTPVerify

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}

	// get stored OTP from Redis
	storedOTP, err := otp.GetOTP(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "OTP expired or not found",
		})
		return
	}

	// compare OTP
	if storedOTP != req.OTP {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid OTP",
		})
		return
	}

	// generate JWT token
	token, err := utils.GenerateJWT(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}