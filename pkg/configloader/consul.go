package configloader

import (
	"encoding/json"
	"erp/pkg/config"
	"erp/pkg/consul"
	"erp/pkg/kafka"
	"os"
	"strconv"
	"strings"
)

type ConfigOption func(serviceName string, client consul.Registry, cfg *config.Config) error

func LoadFromConsul(serviceName string, client consul.Registry, opts ...ConfigOption) (*config.Config, error) {
	cfg := &config.Config{}

	for _, opt := range opts {
		if err := opt(serviceName, client, cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

// postgresConfig, err := fetchPostgresConfig(serviceName, client)
// if err != nil {
// 	return nil, err
// }

// redisConfig, err := fetchRedisConfig(serviceName, client)
// if err != nil {
// 	return nil, err
// }

// kafkaConfig, err := fetchKafkaConfig(serviceName, client)
// if err != nil {
// 	return nil, err
// }

// vaultConfig, err := fetchVaultConfig(client)
// if err != nil {
// 	return nil, err
// }

// 	return &config.Config{
// 		Postgres: *postgresConfig,
// 		Redis: *redisConfig,
// 		Vault:    *vaultConfig,
// 		Kafka: *kafkaConfig,
// 	}, nil
// }

func WithPostgres() ConfigOption {
	return func(serviceName string, client consul.Registry, cfg *config.Config) error {
		p, err := fetchPostgresConfig(serviceName, client)
		if err != nil {
			return err
		}
		cfg.Postgres = *p
		return nil
	}
}

func WithRedis() ConfigOption {
	return func(serviceName string, client consul.Registry, cfg *config.Config) error {
		r, err := fetchRedisConfig(serviceName, client)
		if err != nil {
			return err
		}
		cfg.Redis = *r
		return nil
	}
}

func WithKafka() ConfigOption {
	return func(serviceName string, client consul.Registry, cfg *config.Config) error {
		k, err := fetchKafkaConfig(serviceName, client)
		if err != nil {
			return err
		}
		cfg.Kafka = *k
		return nil
	}
}

func WithVault() ConfigOption {
	return func(_ string, client consul.Registry, cfg *config.Config) error {
		v, err := fetchVaultConfig(client)
		if err != nil {
			return err
		}
		cfg.Vault = *v
		return nil
	}
}

func WithMail() ConfigOption {
	return func(serviceName string, client consul.Registry, cfg *config.Config) error {
		m, err := fetchMailConfig(serviceName, client)
		if err != nil {
			return err
		}
		cfg.Mail = *m
		return nil
	}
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

	// dbStr, err := client.GetKV(serviceName + "/redis/db")
	// if err != nil {
	// 	return nil, err
	// }

	portStr, err := client.GetKV(serviceName + "/redis/port")
	if err != nil {
		return nil, err
	}

	// protocolStr, err := client.GetKV(serviceName + "/redis/protocol")
	// if err != nil {
	// 	return nil, err
	// }

	// db, err := strconv.Atoi(dbStr)
	// if err != nil {
	// 	return nil, err
	// }

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	// protocol, err := strconv.Atoi(protocolStr)
	// if err != nil {
	// 	return nil, err
	// }

	return &config.RedisConfig{
		Host: host,
		Addr: addr,
		// DB:      db,
		Port: port,
		// Protocol: protocol,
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

func fetchKafkaConfig(serviceName string, client consul.Registry) (*config.KafkaConfig, error) {
	broker, err := client.GetKV(serviceName + "/kafka/broker")
	if err != nil {
		return nil, err
	}

	groupId, err := client.GetKV(serviceName + "/kafka/group-id")
	if err != nil {
		return nil, err
	}

	topics := []string{}
	// Expect comma-separated list from Consul (example: "auth-events, other-topic").
	// If the key is missing, fall back to the only topic we currently produce/consume.
	if topicsStr, err := client.GetKV(serviceName + "/kafka/topics"); err == nil {
		topicsStr = strings.TrimSpace(topicsStr)

		// Accept JSON array values from Consul, e.g. ["auth-events","other-topic"].
		if strings.HasPrefix(topicsStr, "[") {
			var jsonTopics []string
			if err := json.Unmarshal([]byte(topicsStr), &jsonTopics); err == nil {
				for _, t := range jsonTopics {
					t = strings.TrimSpace(t)
					if t != "" {
						topics = append(topics, t)
					}
				}
			}
		}

		// If it wasn't JSON, accept comma/space separated strings.
		if len(topics) == 0 {
			parsed := strings.FieldsFunc(topicsStr, func(r rune) bool {
				switch r {
				case ',', ';', ' ', '\n', '\t', '\r':
					return true
				default:
					return false
				}
			})
			for _, t := range parsed {
				t = strings.TrimSpace(t)
				if t != "" {
					topics = append(topics, t)
				}
			}
		}
	}

	// kafka-go requires Topic/GroupTopics when GroupID is set.
	if len(topics) == 0 && groupId != "" {
		topics = []string{kafka.TopicAuthEvents}
	}

	return &config.KafkaConfig{
		Broker:  broker,
		GroupId: groupId,
		Topics:  topics,
	}, nil
}

func fetchMailConfig(serviceName string, client consul.Registry) (*config.MailConfig, error) {
	email, err := client.GetKV(serviceName + "/mail/email")
	if err != nil {
		return nil, err
	}

	return &config.MailConfig{
		Email: email,
	}, err
}
