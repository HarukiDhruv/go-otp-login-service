package auth

import (
	"go-user-auth-api/internal/email"
	"go-user-auth-api/internal/otp"
)

func SendOTP(emailAddr string) (string, error) {

	otpCode, err := otp.GenerateOTP()
	if err != nil {
		return "", err
	}

	err = otp.SaveOTP(emailAddr, otpCode)
	if err != nil {
		return "", err
	}

	err = email.SendOTP(emailAddr, otpCode)
	if err != nil {
		return "", err
	}

	return otpCode, nil
}
