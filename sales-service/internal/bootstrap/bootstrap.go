package bootstrap

import (
	"erp/pkg/app"
	"fmt"
	"os"
	"strconv"
	"sales-service/internal/customer"
	"sales-service/internal/order"
	"sales-service/internal/server"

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

	return app.New(*serviceConfig, router), nil
}
