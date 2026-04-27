package config

type Config struct {
	Service  Service
	Postgres Postgres
	Redis    Redis
}

type Service struct {
	Name string
	Port int
}

type Postgres struct {
	Host    string
	User string
	Password string
	DB      string
	Port    int
	SSLMode string
}

type Redis struct {
	Addr     string
	User string
	Password string
}

type JWTCred struct {
	AccessTokenSecret  string
}