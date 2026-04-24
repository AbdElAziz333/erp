package bootstrap

import (
	"auth-service/internal/security"
	"auth-service/internal/server"
	"auth-service/internal/user"
	"context"
	"erp/pkg/app"
	"erp/pkg/redis"
	"fmt"

	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/etcd"
	database "erp/pkg/postgres"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	ctx := context.Background()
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

	rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	if err != nil {
		return nil, err
	}

	jwtCreds, err := vClient.GetJWTCreds(ctx, cfg.Service.Name)

	jwtService := security.NewJWTService(jwtCreds)

	// repositories
	userRepo := user.NewRepository(db)

	userService := user.NewService(userRepo, jwtService, rdb)
	userHandler := user.NewHandler(userService)

	router := server.NewRouter(userHandler)

	return app.New(cfg.Service.Port, router, eClient), nil
}
