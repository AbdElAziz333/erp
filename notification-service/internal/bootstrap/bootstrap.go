package bootstrap

import (
	"fmt"
	"net/http"

	"erp/pkg/app"
	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/kafka"
	"erp/pkg/redis"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	// ctx := context.Background()
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	registry, err := consul.New(consulAddr)
	if err != nil {
        return nil, fmt.Errorf("failed to initialize registry: %w", err)
    }

	cfg, err := configloader.LoadFromConsul(serviceName, registry)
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

	vClient, _ := vault.NewClient(cfg.Vault)

	rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	if err != nil {
		return nil, err
	}

	kafkaConsumer := kafka.NewConsumer(cfg.Kafka)

	// Placeholder router - notification service might not need an HTTP API, 
	// but the App struct expects one.
	router := http.NewServeMux()

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulRegistry: registry,
		KafkaConsumer: *kafkaConsumer,
	})
}
