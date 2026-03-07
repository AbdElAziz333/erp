package config

type Config struct {
	Service  ServiceConfig
	Postgres PostgresConfig
	Vault    VaultConfig
	Consul   ConsulConfig
	Kafka    KafkaConfig
}

type KafkaConfig struct {
	Brokers []string
}

type ServiceConfig struct {
	Name string
	Port int
}

type PostgresConfig struct {
	Host    string
	Db      string
	Port    int
	SSLMode string
}

type VaultConfig struct {
	Addr  string
	Token string
}

type ConsulConfig struct {
	Addr string
}
