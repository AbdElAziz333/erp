package app

import (
	"auth-service/internal/config"
	"auth-service/internal/discovery"
	//"auth-service/internal/kafka"
	"context"
	"errors"
	"fmt"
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
	//Kafka        *kafka.Producer
}

type App struct {
	server *http.Server
	reg    *discovery.ConsulService
	cfg    config.Config
	//kafka  *kafka.Producer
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
		//kafka:  d.Kafka,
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger := slog.Default()
	if err := a.server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	//if a.kafka != nil {
	//	if err := a.kafka.Close(); err != nil {
	//		logger.Error("kafka producer close error", "error", err)
	//	}
	//}

	if err := discovery.Deregister(a.reg); err != nil {
		logger.Error("discovery deregister error", "error", err)
	}
}
