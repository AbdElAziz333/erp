package app

import (
	"context"
	"erp/pkg/config"
	"erp/pkg/consul"
	"erp/pkg/kafka"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// "github.com/segmentio/kafka-go"
)

type Dependencies struct {
	Config       config.Config
	Router       http.Handler
	ConsulRegistry consul.Registry
	KafkaConsumer kafka.Consumer
	KafkaProducer  kafka.Producer
}

type App struct {
	server *http.Server
	cfg    config.Config
	reg    consul.Registry
}

func New(d Dependencies) (*App, error) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", d.Config.Service.Port),
		Handler: d.Router,
	}

	return &App{
		server: srv,
		cfg:    d.Config,
		reg:    d.ConsulRegistry,
	}, nil
}

func (a *App) Run() {
	if a.reg != nil {
		// Consul might not be ready yet when services start (e.g. docker compose).
		// Retry a few times so registration eventually succeeds.
		const maxAttempts = 5
		var lastErr error
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			if err := a.reg.Register(a.cfg.Service); err == nil {
				lastErr = nil
				break
			} else {
				lastErr = err
				slog.Error("consul register failed",
					"service", a.cfg.Service.Name,
					"attempt", attempt,
					"error", err,
				)
				time.Sleep(time.Duration(attempt) * time.Second)
			}
		}

		if lastErr != nil {
			slog.Error("consul registration ultimately failed; service will still run",
				"service", a.cfg.Service.Name,
				"error", lastErr,
			)
		}
	}

	go func() {
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()

	logger := slog.Default()
	if err := a.server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	if a.reg != nil {
		if err := a.reg.Deregister(); err != nil {
			logger.Error("consul deregister error", "error", err)
		}
	}
}
