package bootstrap

import (
	"auth-service/internal/security"
	"auth-service/internal/server"
	"auth-service/internal/user"
	"erp/pkg/app"
	"erp/pkg/redis"
	"fmt"
	"os"
	"strconv"

	"erp/pkg/config"
	database "erp/pkg/postgres"

	"github.com/joho/godotenv"
)

func LoadEnv() (*config.Service, *config.Postgres, *config.Redis, *config.JWTCred) {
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
	redisAddr := os.Getenv("REDIS_ADDR")
	redisUsername := os.Getenv("REDIS_USER")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")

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
	}, &config.Redis{
		Addr: redisAddr,
		User: redisUsername,
		Password: redisPassword,
	}, &config.JWTCred{AccessTokenSecret: accessTokenSecret}
}

func New() (*app.App, error) {
	serviceConfig, postgresConfig, redisConfig, jwtCreds := LoadEnv()

	db, err := database.NewPostgres(*postgresConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}

	rdb, err := redis.NewClient(*redisConfig)
	if err != nil {
		return nil, err
	}

	jwtService := security.NewJWTService(*jwtCreds)

	// repositories
	userRepo := user.NewRepository(db)

	userService := user.NewService(userRepo, jwtService, rdb)
	userHandler := user.NewHandler(userService)

	router := server.NewRouter(userHandler)

	return app.New(*serviceConfig, router), nil
}
