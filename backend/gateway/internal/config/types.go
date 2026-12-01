package config

import pkgconfig "aziz.dev/pkg/config"

type AppConfig struct {
	Service pkgconfig.Service
	JWT pkgconfig.JWTCred
}