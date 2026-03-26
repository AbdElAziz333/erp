package bootstrap

import (
	"erp/pkg/app"
	"fmt"
	"inventory-service/internal/server"
	"inventory-service/internal/inventory"

	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/postgres"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	registry, err := consul.New(consulAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize registry: %w", err)
	}

	cfg, err := configloader.LoadFromConsul(
		serviceName, 
		registry,
		configloader.WithPostgres(),
		configloader.WithVault(),
		// configloader.WithKafka(),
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

	vClient, _ := vault.NewClient(cfg.Vault)

	db, err := database.NewPostgres(cfg.Service.Name, cfg.Postgres, vClient)

	// rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	// if err != nil {
	// 	return nil, err
	// }

	inventoryRepo := inventory.NewRepository(db)

	inventoryService := inventory.NewService(inventoryRepo)

	inventoryHandler := inventory.NewHandler(inventoryService)

	router := server.NewRouter(inventoryHandler)

	return app.New(app.Dependencies{
		Config:         *cfg,
		Router:         router,
		ConsulRegistry: registry,
	})
}
