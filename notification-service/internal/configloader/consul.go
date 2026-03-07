package configloader

import (
	"notification-service/internal/config"
	"fmt"
	"os"
	"strconv"
	"strings"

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

	kafkaConfig, err := fetchKafkaConfig(client)
	if err != nil {
		return nil, err
	}

	return &config.Config{
		Postgres: *postgresConfig,
		Vault:    *vaultConfig,
		Kafka:    *kafkaConfig,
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
	host, err := getKV(client, "services/notification-service/postgres/host")
	if err != nil {
		return nil, err
	}

	db, err := getKV(client, "services/notification-service/postgres/db")
	if err != nil {
		return nil, err
	}

	portStr, err := getKV(client, "services/notification-service/postgres/port")
	if err != nil {
		return nil, err
	}

	sslmode, err := getKV(client, "services/notification-service/postgres/sslmode")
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
	host, err := getKV(client, "services/notification-service/vault/host")
	if err != nil {
		return nil, err
	}

	portStr, err := getKV(client, "services/notification-service/vault/port")
	if err != nil {
		return nil, err
	}

	addr := host + ":" + portStr
	if !strings.HasPrefix(addr, "http") {
		addr = "http://" + addr
	}

	token := os.Getenv("VAULT_TOKEN")

	return &config.VaultConfig{
		Addr:  addr,
		Token: token,
	}, nil
}

func fetchKafkaConfig(client *api.Client) (*config.KafkaConfig, error) {
	brokersStr, err := getKV(client, "services/notification-service/kafka/brokers")
	if err != nil {
		// Default to kafka:9092 if not found
		return &config.KafkaConfig{
			Brokers: []string{"kafka:9092"},
		}, nil
	}

	brokers := strings.Split(brokersStr, ",")

	return &config.KafkaConfig{
		Brokers: brokers,
	}, nil
}
