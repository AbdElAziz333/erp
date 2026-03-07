package config

type Config struct {
	Service  ServiceConfig
	Postgres PostgresConfig
	Vault    VaultConfig
	Consul   ConsulConfig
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
