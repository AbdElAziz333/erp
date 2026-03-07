package bootstrap

import (
	"notification-service/internal/app"
	"notification-service/internal/config"
	"notification-service/internal/configloader"
	"notification-service/internal/discovery"
	"notification-service/internal/kafka"
	"notification-service/internal/secrets"
	"net/http"
)

func New() (*app.App, error) {
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	consulClient, err := discovery.NewConsulClient(consulAddr)
	if err != nil {
		return nil, err
	}

	cfg, err := configloader.LoadFromConsul(consulClient)
	if err != nil {
		return nil, err
	}

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}

	kafkaConsumer := kafka.NewConsumer(cfg.Kafka)

	// Placeholder router - notification service might not need an HTTP API, 
	// but the App struct expects one.
	router := http.NewServeMux()

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulClient: consulClient,
		Kafka:        kafkaConsumer,
	})
}
