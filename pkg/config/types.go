package config

type Config struct {
	Service  ServiceConfig
	Postgres PostgresConfig
	Redis RedisConfig
	Vault    VaultConfig
	Consul   ConsulConfig
	Kafka KafkaConfig
	Mail MailConfig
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

type RedisConfig struct {
	Host string
	Addr string
	Port int
	Protocol int
	DB int
}

type VaultConfig struct {
	Addr  string
	Token string
}

type ConsulConfig struct {
	Addr string
}

type KafkaConfig struct {
	Broker string
	GroupId string
	Topics []string
}

type MailConfig struct {
	Email string
}