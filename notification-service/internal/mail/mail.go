package mail

import (
	"net/smtp"
	"notification-service/internal/config"
	"notification-service/internal/secrets"

	"github.com/hashicorp/vault/api"
)

type MailClient struct {
	auth smtp.Auth
}

func NewClient(cfg config.MailConfig, vault *api.Client) (*MailClient, error) {
	creds, err := secrets.GetMailCred(vault)
	if err != nil {
		return nil, err
	}

	auth := smtp.PlainAuth(
		"",
		cfg.Email,
		creds.Password,
		"smtp.gmail.com",
	)

	return &MailClient{
		auth: auth,
	}, nil
}

func sendMail(client *MailClient, from string, to string, msg string) error {
	err := smtp.SendMail(
		"smtp.gmail.com:587",
		client.auth,
		from,
		[]string{to},
		[]byte(msg),
	)

	if err != nil {
		return err
	}

	return nil
}