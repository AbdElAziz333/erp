package app

import (
	"context"
	"errors"
	"fmt"
	"notification-service/internal/config"
	"notification-service/internal/discovery"
	"notification-service/internal/kafka"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hashicorp/consul/api"
)

type Dependencies struct {
	Config       config.Config
	Router       http.Handler
	ConsulClient *api.Client
	Kafka        *kafka.Consumer
}

type App struct {
	server *http.Server
	reg    *discovery.ConsulService
	cfg    config.Config
	kafka  *kafka.Consumer
}

func New(d Dependencies) (*App, error) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", d.Config.Service.Port),
		Handler: d.Router,
	}

	reg, err := discovery.RegisterService(
		d.ConsulClient,
		d.Config.Service,
	)
	if err != nil {
		return nil, err
	}

	return &App{
		server: srv,
		reg:    reg,
		cfg:    d.Config,
		kafka:  d.Kafka,
	}, nil
}

func (a *App) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if a.kafka != nil {
		go a.kafka.Start(ctx)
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

	cancel() // Stop Kafka consumer

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	logger := slog.Default()
	if err := a.server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	if a.kafka != nil {
		if err := a.kafka.Close(); err != nil {
			logger.Error("kafka consumer close error", "error", err)
		}
	}

	if err := discovery.Deregister(a.reg); err != nil {
		logger.Error("discovery deregister error", "error", err)
	}
}
