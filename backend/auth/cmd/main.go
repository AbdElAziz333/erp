package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/auth/internal/config"
	"aziz.dev/auth/internal/security"
	"aziz.dev/auth/internal/server"
	"aziz.dev/auth/internal/user"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
	"aziz.dev/pkg/redis"
)

func main() {
	app.Main("auth", run)
}

func run(ctx context.Context, cfg *appconfig.AppConfig) error {
	pgDB, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer func() {
		if sqlDB, err := pgDB.DB(); err != nil {
			_ = sqlDB.Close()
		}
	}()

	rdb, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	userHandler := user.NewHandler(user.NewService(user.NewRepository(pgDB), security.NewJWTService(cfg.Jwt), rdb))
	return httpserver.Run(ctx, "auth", cfg.Service.Port, server.NewRouter(userHandler))
}