package bootstrap

import (
	"auth-service/internal/auth"
	"auth-service/internal/otp"
	"auth-service/internal/security"
	"auth-service/internal/server"
	"auth-service/internal/user"
	"context"
	"erp/pkg/app"
	"erp/pkg/kafka"
	"erp/pkg/redis"
	"fmt"

	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/database"
	"erp/pkg/vault"
)

func New() (*app.App, error) {
	ctx := context.Background()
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

	kafkaProducer := kafka.NewProducer()
	
	db, err := database.NewPostgres(cfg.Service.Name, cfg.Postgres, vClient)
	
	rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	if err != nil {
		return nil, err
	}

	jwtCreds, err := vClient.GetJWTCreds(ctx, cfg.Service.Name)

	jwtService := security.NewJWTService(jwtCreds)
	otpService := otp.NewService()

	// repositories
	userRepo := user.NewRepository(db)

	authService := auth.NewService(userRepo, jwtService, otpService, rdb)
	authHandler := auth.NewHandler(authService)

	userService := user.NewService(userRepo, jwtService)
	userHandler := user.NewHandler(userService)

	router := server.NewRouter(authHandler, userHandler)

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulRegistry: registry,
	})
}
