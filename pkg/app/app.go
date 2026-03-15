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
}

func New(d Dependencies) (*App, error) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", d.Config.Service.Port),
		Handler: d.Router,
	}

	return &App{
		server: srv,
		cfg:    d.Config,
	}, nil
}

func (a *App) Run() {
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
}
