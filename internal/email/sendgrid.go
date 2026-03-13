package email

import (
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

func SendOTP(to string, otp string) error {

	fromEmail := os.Getenv("EMAIL_FROM")
	apiKey := os.Getenv("SENDGRID_API_KEY")

	from := mail.NewEmail("Auth Service", fromEmail)
	subject := "Your Login OTP"
	toEmail := mail.NewEmail("", to)

	content := "Your OTP is: " + otp + "\n\nThis OTP expires in 5 minutes."

	message := mail.NewSingleEmail(from, subject, toEmail, content, content)

	client := sendgrid.NewSendClient(apiKey)

	_, err := client.Send(message)

	return err
}
