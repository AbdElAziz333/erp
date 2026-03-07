package configloader

import (
	"auth-service/internal/config"
	"fmt"
	"os"
	"strconv"

	"github.com/hashicorp/consul/api"
)

func LoadFromConsul(client *api.Client) (*config.Config, error) {
	postgresConfig, err := fetchPostgresConfig(client)
	if err != nil {
		return nil, err
	}

	vaultConfig, err := fetchVaultConfig(client)
	if err != nil {
		return nil, err
	}

	return &config.Config{
		Postgres: *postgresConfig,
		Vault:    *vaultConfig,
	}, nil
}

func getKV(client *api.Client, key string) (string, error) {
	kv, _, err := client.KV().Get(key, nil)
	if err != nil {
		return "", fmt.Errorf("discovery get %s: %w", key, err)
	}

	if kv == nil {
		return "", fmt.Errorf("discovery key %s not found", key)
	}

	return string(kv.Value), nil
}

func fetchPostgresConfig(client *api.Client) (*config.PostgresConfig, error) {
	host, err := getKV(client, "auth-service/postgres/host")
	if err != nil {
		return nil, err
	}

	db, err := getKV(client, "auth-service/postgres/db")
	if err != nil {
		return nil, err
	}

	portStr, err := getKV(client, "auth-service/postgres/port")
	if err != nil {
		return nil, err
	}

	sslmode, err := getKV(client, "auth-service/postgres/sslmode")
	if err != nil {
		return nil, err
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	return &config.PostgresConfig{
		Host:    host,
		Db:      db,
		Port:    port,
		SSLMode: sslmode,
	}, nil
}

func fetchVaultConfig(client *api.Client) (*config.VaultConfig, error) {
	addr, err := getKV(client, "infra/vault/addr")
	if err != nil {
		return nil, err
	}

	token := os.Getenv("VAULT_TOKEN")

	return &config.VaultConfig{
		Addr:  addr,
		Token: token,
	}, nil
}
