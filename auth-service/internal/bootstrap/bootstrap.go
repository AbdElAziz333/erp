package bootstrap

import (
	"auth-service/internal/app"
	"auth-service/internal/config"
	"auth-service/internal/configloader"
	"auth-service/internal/database"
	"auth-service/internal/discovery"
	"auth-service/internal/kafka"
	"auth-service/internal/secrets"
	"auth-service/internal/security"
	"auth-service/internal/server"
	"auth-service/internal/user"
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

	kafkaProducer := kafka.NewProducer(cfg.Kafka)

	vaultClient, err := secrets.NewVaultClient(cfg.Vault)
	if err != nil {
		return nil, err
	}

	db, err := database.NewPostgres(cfg.Postgres, vaultClient)
	if err != nil {
		return nil, err
	}

	jwtCreds, err := secrets.GetJwtCred(vaultClient)
	if err != nil {
		return nil, err
	}

	jwtService := security.NewJWTService(jwtCreds)

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo, jwtService)
	userHandler := user.NewHandler(userService)
	router := server.NewRouter(userHandler, jwtService)

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulClient: consulClient,
		Kafka:        kafkaProducer,
	})
}
