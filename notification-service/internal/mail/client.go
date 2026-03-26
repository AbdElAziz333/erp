package mail

import (
	"context"
	"erp/pkg/config"
	"erp/pkg/vault"
	"net/smtp"
)

type MailClient struct {
	auth smtp.Auth
}

func NewClient(serviceName string, cfg config.MailConfig, sp vault.SecretProvider) (*MailClient, error) {
	creds, err := sp.GetMailCreds(context.Background(), serviceName)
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