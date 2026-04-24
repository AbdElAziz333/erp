package app

import (
	"context"
	"erp/pkg/etcd"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	server *http.Server
	reg    *etcd.Client
}

func New(port int, router http.Handler, reg *etcd.Client) *App {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	return &App{
		server: srv,
		reg:    reg,
	}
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

	if a.reg != nil {
		if err := a.reg.Deregister(); err != nil {
			logger.Error("etcd deregister error", "error", err)
		}
	}
}
