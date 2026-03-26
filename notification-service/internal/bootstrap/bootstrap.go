package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"notification-service/internal/mail"
	"notification-service/internal/server"

	"erp/pkg/app"
	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/kafka"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	ctx := context.Background()
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	registry, err := consul.New(consulAddr)
	if err != nil {
        return nil, fmt.Errorf("failed to initialize registry: %w", err)
    }

	cfg, err := configloader.LoadFromConsul(serviceName, registry, 
		configloader.WithKafka(), 
		configloader.WithMail(), 
		configloader.WithVault(),
	)
	if err != nil {
        return nil, fmt.Errorf("failed to load config from consul: %w", err)
    }

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}
	cfg.Consul = config.ConsulConfig{
		Addr: consulAddr,
	}

	// `cfg.Kafka.Topics` is already decoded as []string by configloader,
	// so no extra JSON unmarshalling is required here.

	vClient, _ := vault.NewClient(cfg.Vault)

	mailClient, err := mail.NewClient(cfg.Service.Name, cfg.Mail, vClient)
	if err != nil {
		return nil, err
	}

	emailService := mail.NewEmailService(mailClient, cfg.Mail.Email)

	kafkaConsumer := kafka.NewConsumer(cfg.Kafka)
	kafkaConsumer.Start(ctx, func(msg []byte) error {
		var base map[string]interface{}
	
		if err := json.Unmarshal(msg, &base); err != nil {
			return err
		}
	
		switch base["type"] {
			case "user_signed_up":
				var event kafka.UserSignedupEvent
				if err := json.Unmarshal(msg, &event); err != nil {
					return err
				}
	
				return emailService.SendOTP(event.Email, event.OTP)
			
			case "otp_verified":
				var event kafka.VerifiedOTPEvent
				if err := json.Unmarshal(msg, &event); err != nil {
					return err
				}
	
				return emailService.SendWelcome(event.Email, event.Fullname)
	
			default:
				fmt.Println("unknown event type")
			}
	
			return nil
		})

	router := server.NewRouter()

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulRegistry: registry,
		KafkaConsumer: *kafkaConsumer,
	})
}
