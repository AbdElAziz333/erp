package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Service ServiceConfig
	Database DatabaseConfig
	Vault VaultConfig
	Consul ConsulConfig
}

type ServiceConfig struct {
	Name string
	Port int
}

type DatabaseConfig struct {
	Host string
	Db string
	Port int
	SSLMode string
}

type VaultConfig struct {
	Addr string
	Token string
}

type ConsulConfig struct {
	Addr string
}

func LoadConfig() Config {
	if os.Getenv("APP_ENV")	== "local" {
		if err := godotenv.Load(); err != nil {
			log.Fatal("Failed to load .env")
		}
	}

	port, _ := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	dbPort, _ := strconv.Atoi(os.Getenv("POSTGRES_PORT"))

	return Config{
		Service: ServiceConfig{
			Name: os.Getenv("SERVICE_NAME"),
			Port: port,
		},
		Database: DatabaseConfig{
			Host: os.Getenv("POSTGRES_HOST"),
			Db: os.Getenv("POSTGRES_DB"),
			Port: dbPort,
			SSLMode: os.Getenv("POSTGRES_SSLMODE"),
		},
		Vault: VaultConfig{
			Addr: os.Getenv("VAULT_ADDR"),
			Token: os.Getenv("VAULT_TOKEN"),
		},
		Consul: ConsulConfig{
			Addr: os.Getenv("CONSUL_ADDR"),
		},
	}
}