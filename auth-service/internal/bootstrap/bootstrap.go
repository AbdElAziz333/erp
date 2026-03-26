package bootstrap

import (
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
	"erp/pkg/postgres"
	"erp/pkg/vault"
)

const (
	TopicSendOTP = "otp.send"
	TopicUserVerified = "user.verified"
)

func New() (*app.App, error) {
	ctx := context.Background()
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	registry, err := consul.New(consulAddr)
	if err != nil {
        return nil, fmt.Errorf("failed to initialize registry: %w", err)
    }

	cfg, err := configloader.LoadFromConsul(
		serviceName, registry, 
		configloader.WithPostgres(), 
		configloader.WithRedis(), 
		configloader.WithVault(), 
		configloader.WithKafka(),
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

	// kafka.CreateTopic(cfg.Kafka.Broker, "user.signup", 3)
	// // kafka.CreateTopic(cfg.Kafka.Broker, "otp.sent", 3)
	// kafka.CreateTopic(cfg.Kafka.Broker, "user.verified", 3)

	kafkaProducer := kafka.NewProducer(cfg.Kafka)
	
	db, err := database.NewPostgres(cfg.Service.Name, cfg.Postgres, vClient)
	
	rdb, err := redis.NewClient(cfg.Service.Name, cfg.Redis, vClient)
	if err != nil {
		return nil, err
	}

	jwtCreds, err := vClient.GetJWTCreds(ctx, cfg.Service.Name)

	jwtService := security.NewJWTService(jwtCreds)

	// repositories
	userRepo := user.NewRepository(db)

	userService := user.NewService(userRepo, jwtService, rdb, kafkaProducer)
	userHandler := user.NewHandler(userService)

	router := server.NewRouter(userHandler)

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulRegistry: registry,
	})
}
