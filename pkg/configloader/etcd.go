package configloader

import (
	"erp/pkg/config"
	"fmt"
	"os"
	"strconv"
)

type Registry interface {
	GetPrefix(prefix string) (map[string]string, error)
}

type ConfigOption func(*config.Config, map[string]string)

func LoadFromEtcd(serviceName string, client Registry, opts ...ConfigOption) (*config.Config, error) {
	servicePrefix := fmt.Sprintf("config/%s/", serviceName)
	infraPrefix := "config/infra/"

	sMap, err := client.GetPrefix(servicePrefix)
	if err != nil {
		return nil, err
	}

	iMap, err := client.GetPrefix(infraPrefix)
	if err != nil {
		return nil, err
	}

	allData := make(map[string]string)
	for k, v := range sMap {
		allData[k] = v
	}
	for k, v := range iMap {
		allData[k] = v
	}

	cfg := &config.Config{}
	cfg.Service.Name = serviceName

	for _, opt := range opts {
		opt(cfg, allData)
	}

	return cfg, nil
}

func WithPostgres() ConfigOption {
	return func(cfg *config.Config, data map[string]string) {
		prefix := fmt.Sprintf("config/%s/", cfg.Service.Name)
		port, _ := strconv.Atoi(data[prefix+"postgres/port"])
		cfg.Postgres = config.PostgresConfig{
			Host:    data[prefix+"postgres/host"],
			Db:      data[prefix+"postgres/db"],
			Port:    port,
			SSLMode: data[prefix+"postgres/sslmode"],
		}
	}
}

func WithRedis() ConfigOption {
	return func(cfg *config.Config, data map[string]string) {
		prefix := fmt.Sprintf("config/%s/", cfg.Service.Name)
		port, _ := strconv.Atoi(data[prefix+"redis/port"])
		cfg.Redis = config.RedisConfig{
			Host: data[prefix+"redis/host"],
			Addr: data[prefix+"redis/addr"],
			Port: port,
		}
	}
}

func WithVault() ConfigOption {
	return func(cfg *config.Config, data map[string]string) {
		prefix := "config/infra/"
		cfg.Vault = config.VaultConfig{
			Addr:  data[prefix+"vault/addr"],
			Token: os.Getenv("VAULT_TOKEN"),
		}
	}
}
