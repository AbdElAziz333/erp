package bootstrap

import (
	"erp/pkg/app"
	"fmt"
	"sales-service/internal/customer"
	"sales-service/internal/order"
	"sales-service/internal/server"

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
		return nil, fmt.Errorf("failed to initialize registry: %w", err)
	}

	cfg, err := configloader.LoadFromEtcd(
		serviceName, eClient,
		configloader.WithPostgres(),
		configloader.WithVault(),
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
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}

	// repositories
	customerRepo := customer.NewRepository(db)
	orderRepo := order.NewRepository(db)

	// services
	customerService := customer.NewService(customerRepo)
	orderService := order.NewService(orderRepo)

	// handlers
	customerHandler := customer.NewHandler(customerService)
	orderHandler := order.NewHandler(orderService)

	router := server.NewRouter(customerHandler, orderHandler)

	return app.New(cfg.Service.Port, router, eClient), nil
}
