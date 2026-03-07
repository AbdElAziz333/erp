package configloader

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadEnv() (string, int, string) {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "local" || appEnv == "" {
		_ = godotenv.Load()
	}

	serviceName := os.Getenv("SERVICE_NAME")
	servicePort, _ := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	consulAddr := os.Getenv("CONSUL_ADDR")

	return serviceName, servicePort, consulAddr
}
