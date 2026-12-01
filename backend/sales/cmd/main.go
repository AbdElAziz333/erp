package main

import (
	"context"
	"fmt"

	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
	appconfig "aziz.dev/sales/config"
	"aziz.dev/sales/internal/customer"
	"aziz.dev/sales/internal/order"
	"aziz.dev/sales/internal/server"
)

func main() {
	app.Main("sales", run)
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

	customerHandler := customer.NewHandler(customer.NewService(customer.NewRepository(pgDB)))
	orderHandler := order.NewHandler(order.NewService(order.NewRepository(pgDB)))

	return httpserver.Run(ctx, "sales", cfg.Service.Port, server.NewRouter(customerHandler, orderHandler))
}