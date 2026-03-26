package mail

import "fmt"

type EmailService struct {
	mailClient *MailClient
	from       string
}

func NewEmailService(client *MailClient, from string) *EmailService {
	return &EmailService{
		mailClient: client,
		from:       from,
	}
}

func (s *EmailService) SendOTP(email, otp string) error {
	msg := fmt.Sprintf(
		"Subject: Verify your email\n\nYour OTP is: %s",
		otp,
	)

	return sendMail(s.mailClient, s.from, email, msg)
}

func (s *EmailService) SendWelcome(email, name string) error {
	msg := fmt.Sprintf(
		"Subject: Welcome!\n\nHello %s, your account is verified.",
		name,
	)

	return sendMail(s.mailClient, s.from, email, msg)
}