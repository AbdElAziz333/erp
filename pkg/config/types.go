package config

type Config struct {
	Service  ServiceConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Vault    VaultConfig
	Etcd     EtcdConfig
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
	Host     string
	Addr     string
	Port     int
	Protocol int
	DB       int
}

type VaultConfig struct {
	Addr  string
	Token string
}

type EtcdConfig struct {
	Addr string
}