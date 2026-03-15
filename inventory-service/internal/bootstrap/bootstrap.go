package bootstrap

import (
	"inventory-service/internal/server"
	"erp/pkg/app"
	"erp/pkg/redis"
	"fmt"

	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/database"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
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
	
	db, err := database.NewPostgres(cfg.Service.Name, cfg.Postgres, vClient)
	
	rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	if err != nil {
		return nil, err
	}

	router := server.NewRouter()

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulRegistry: registry,
	})
}