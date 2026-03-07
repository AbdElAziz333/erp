package configloader

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadEnv() (string, int, string) {
	// Try to load .env if APP_ENV is "local" or NOT set
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "local" || appEnv == "" {
		_ = godotenv.Load()
	}

	serviceName := os.Getenv("SERVICE_NAME")
	servicePort, _ := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	consulAddr := os.Getenv("CONSUL_ADDR")

	fmt.Printf("APP_ENV: %s\n", appEnv)
	fmt.Printf("Service Name: %s\n", serviceName)
	fmt.Printf("Service Port: %d\n", servicePort)
	fmt.Printf("Consul Addr: %s\n", consulAddr)

	return serviceName, servicePort, consulAddr
}
