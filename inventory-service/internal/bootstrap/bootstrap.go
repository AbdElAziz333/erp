package bootstrap

import (
	"inventory-service/internal/app"
	"inventory-service/internal/config"
	"inventory-service/internal/configloader"
	"inventory-service/internal/database"
	"inventory-service/internal/discovery"
	"inventory-service/internal/kafka"
	"inventory-service/internal/product"
	"inventory-service/internal/secrets"
	"inventory-service/internal/security"
	"inventory-service/internal/server"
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

	// Auto-migrate tables (Simple way for now)
	if err := db.AutoMigrate(&product.Category{}, &product.Product{}, &product.Stock{}); err != nil {
		return nil, err
	}

	jwtCreds, err := secrets.GetJwtCred(vaultClient)
	if err != nil {
		return nil, err
	}
	jwtService := security.NewJWTService(jwtCreds)

	productRepo := product.NewRepository(db)
	productService := product.NewService(productRepo)
	productHandler := product.NewHandler(productService)
	router := server.NewRouter(productHandler, jwtService)

	return app.New(app.Dependencies{
		Config:       *cfg,
		Router:       router,
		ConsulClient: consulClient,
		Kafka:        kafkaProducer,
	})
}
