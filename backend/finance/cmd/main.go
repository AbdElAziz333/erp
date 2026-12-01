package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/finance/internal/config"
	"aziz.dev/finance/internal/account"
	"aziz.dev/finance/internal/invoice"
	"aziz.dev/finance/internal/journal"
	"aziz.dev/finance/internal/payment"
	"aziz.dev/finance/internal/server"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
)

func main() {
	app.Main("finance", run)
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

	accountHandler := account.NewHandler(account.NewService(account.NewRepository(pgDB)))
	invoiceHandler := invoice.NewHandler(invoice.NewService(invoice.NewRepository(pgDB)))
	journalHandler := journal.NewHandler(journal.NewService(journal.NewRepository(pgDB)))
	paymentHandler := payment.NewHandler(payment.NewService(payment.NewRepository(pgDB)))

	return httpserver.Run(ctx, "finance", cfg.Service.Port, server.NewRouter(accountHandler, invoiceHandler, journalHandler, paymentHandler))
}