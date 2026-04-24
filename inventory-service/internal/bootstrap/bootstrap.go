package bootstrap

import (
	"erp/pkg/app"
	"fmt"
	"inventory-service/internal/inventory"
	"inventory-service/internal/server"

	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/etcd"
	database "erp/pkg/postgres"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	serviceName, servicePort, etcdAddr := configloader.LoadEnv()

	eClient, err := etcd.New([]string{etcdAddr})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize etcd client: %w", err)
	}

	cfg, err := configloader.LoadFromEtcd(
		serviceName,
		eClient,
		configloader.WithVault(),
		configloader.WithPostgres(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load config from etcd: %w", err)
	}

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}
	cfg.Etcd = config.EtcdConfig{
		Addr: etcdAddr,
	}

	vClient, _ := vault.NewClient(cfg.Vault)

	db, err := database.NewPostgres(cfg.Service.Name, cfg.Postgres, vClient)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}

	inventoryRepo := inventory.NewRepository(db)

	inventoryService := inventory.NewService(inventoryRepo)

	inventoryHandler := inventory.NewHandler(inventoryService)

	router := server.NewRouter(inventoryHandler)

	return app.New(cfg.Service.Port, router, eClient), nil
}
