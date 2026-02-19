package configloader

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadEnv() (string, int, string) {
	if os.Getenv("APP_ENV") == "local" {
		if err := godotenv.Load(); err != nil {
			log.Fatal("Failed to load .env, running in local")
		}
	}

	serviceName := os.Getenv("SERVICE_NAME")
	servicePort, _ := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	consulAddr := os.Getenv("CONSUL_ADDR")

	return serviceName, servicePort, consulAddr
}
