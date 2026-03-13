package auth

// OTPRequest represents the request body for requesting an OTP
type OTPRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// OTPVerify represents the request body for verifying an OTP
type OTPVerify struct {
	Email string `json:"email" binding:"required,email"`
	OTP   string `json:"otp" binding:"required,len=6"`
}
