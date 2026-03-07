package config

type Config struct {
	Service ServiceConfig
	Vault   VaultConfig
	Consul  ConsulConfig
}

type ServiceConfig struct {
	Name string
	Port int
}

type VaultConfig struct {
	Addr  string
	Token string
}

type ConsulConfig struct {
	Addr string
}
