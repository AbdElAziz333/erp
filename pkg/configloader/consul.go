package configloader

import (
	"erp/pkg/config"
	"erp/pkg/consul"
	"os"
	"strconv"
)

func LoadFromConsul(serviceName string, client consul.Registry) (*config.Config, error) {
	postgresConfig, err := fetchPostgresConfig(serviceName, client)
	if err != nil {
		return nil, err
	}

	redisConfig, err := fetchRedisConfig(serviceName, client)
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
		Redis: *redisConfig,
		Vault:    *vaultConfig,
		Kafka: *kafkaConfig,
	}, nil
}

func fetchPostgresConfig(serviceName string, client consul.Registry) (*config.PostgresConfig, error) {
	host, err := client.GetKV(serviceName + "/postgres/host")
	if err != nil {
		return nil, err
	}

	db, err := client.GetKV(serviceName + "/postgres/db")
	if err != nil {
		return nil, err
	}

	portStr, err := client.GetKV(serviceName + "/postgres/port")
	if err != nil {
		return nil, err
	}

	sslmode, err := client.GetKV(serviceName + "/postgres/sslmode")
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

func fetchRedisConfig(serviceName string, client consul.Registry) (*config.RedisConfig, error) {
	host, err := client.GetKV(serviceName + "/redis/host")
	if err != nil {
		return nil, err
	}

	addr, err := client.GetKV(serviceName + "/redis/addr")
	if err != nil {
		return nil, err
	}

	dbStr, err := client.GetKV(serviceName + "/redis/db")
	if err != nil {
		return nil, err
	}

	portStr, err := client.GetKV(serviceName + "/redis/port")
	if err != nil {
		return nil, err
	}

	protocolStr, err := client.GetKV(serviceName + "/redis/protocol")
	if err != nil {
		return nil, err
	}

	db, err := strconv.Atoi(dbStr)
	if err != nil {
		return nil, err
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	protocol, err := strconv.Atoi(protocolStr)
	if err != nil {
		return nil, err
	}

	return &config.RedisConfig{
		Host:    host,
		Addr:    addr,
		DB:      db,
		Port:    port,
		Protocol: protocol,
	}, nil
}

func fetchVaultConfig(client consul.Registry) (*config.VaultConfig, error) {
	addr, err := client.GetKV("infra/vault/addr")
	if err != nil {
		return nil, err
	}

	token := os.Getenv("VAULT_TOKEN")

	return &config.VaultConfig{
		Addr:  addr,
		Token: token,
	}, nil
}

func fetchKafkaConfig(client consul.Registry) (*config.KafkaConfig, error) {
	broker, err := client.GetKV("infra/kafka/broker")
	if err != nil {
		return nil, err
	}

	topic, err := client.GetKV("infra/kafka/topic")
	if err != nil {
		return nil, err
	}

	groupId, err := client.GetKV("infra/kafka/groupId")
	if err != nil {
		return nil, err
	}

	return &config.KafkaConfig{
		Broker: broker,
		Topic: topic,
		GroupId: groupId,
	}, err
}
