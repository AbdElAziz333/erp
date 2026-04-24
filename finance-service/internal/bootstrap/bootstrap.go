package bootstrap

import (
	"erp/pkg/app"
	"finance-service/internal/account"
	"finance-service/internal/invoice"
	"finance-service/internal/journal"
	"finance-service/internal/payment"
	"finance-service/internal/server"
	"fmt"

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
		configloader.WithRedis(),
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

	// rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	// if err != nil {
	// 	return nil, err
	// }

	// repositories
	accountRepo := account.NewRepository(db)
	invoiceRepo := invoice.NewRepository(db)
	journalRepo := journal.NewRepository(db)
	paymentRepo := payment.NewRepository(db)

	// services
	accountService := account.NewService(accountRepo)
	invoiceService := invoice.NewService(invoiceRepo)
	journalService := journal.NewService(journalRepo)
	paymentService := payment.NewService(paymentRepo, journalRepo, invoiceRepo)

	// handlers
	accountHandler := account.NewHandler(accountService)
	invoiceHandler := invoice.NewHandler(invoiceService)
	journalHandler := journal.NewHandler(journalService)
	paymentHandler := payment.NewHandler(paymentService)

	router := server.NewRouter(accountHandler, invoiceHandler, journalHandler, paymentHandler)

	return app.New(cfg.Service.Port, router, eClient), nil
}
