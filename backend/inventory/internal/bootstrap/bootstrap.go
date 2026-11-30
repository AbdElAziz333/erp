package bootstrap

import (
	"erp/pkg/app"
	"fmt"
	"inventory-service/internal/inventory"
	"inventory-service/internal/server"
	"os"
	"strconv"

	"erp/pkg/config"
	database "erp/pkg/postgres"

	"github.com/joho/godotenv"
)

func LoadEnv() (*config.Service, *config.Postgres) {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "local" {
		_ = godotenv.Load()
	}

	serviceName := os.Getenv("SERVICE_NAME")
	servicePort, _ := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	postgresDB := os.Getenv("POSTGRES_DB")
	postgresHost := os.Getenv("POSTGRES_HOST")
	postgresPort := os.Getenv("POSTGRES_PORT")
	postgresSSLMode := os.Getenv("POSTGRES_SSLMODE")
	postgresUsername := os.Getenv("POSTGRES_USER")
	postgresPassword := os.Getenv("POSTGRES_PASSWORD")

	postgresPortStr, err := strconv.Atoi(postgresPort)
	if err != nil {
		panic(fmt.Errorf("failed to parse postgres port: %w", err))
	}

	return &config.Service{
		Name: serviceName,
		Port: servicePort,
	}, &config.Postgres{
		Host: postgresHost,
		DB: postgresDB,
		Port: postgresPortStr,
		SSLMode: postgresSSLMode,
		User: postgresUsername,
		Password: postgresPassword,
	}
}

func New() (*app.App, error) {
	serviceConfig, postgresConfig := LoadEnv()

	db, err := database.NewPostgres(*postgresConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}

	inventoryRepo := inventory.NewRepository(db)

	inventoryService := inventory.NewService(inventoryRepo)

	inventoryHandler := inventory.NewHandler(inventoryService)

	router := server.NewRouter(inventoryHandler)

	return app.New(*serviceConfig, router), nil
}
