package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/inventory/internal/config"
	"aziz.dev/inventory/internal/inventory"
	"aziz.dev/inventory/internal/server"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
)

func main() {
	app.Main("inventory", run)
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

	inventoryHandler := inventory.NewHandler(inventory.NewService(inventory.NewRepository(pgDB)))

	return httpserver.Run(ctx, "inventory", cfg.Service.Port, server.NewRouter(inventoryHandler))
}