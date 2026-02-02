package app

import (
	"context"
	"fmt"
	"auth-service/internal/config"
	"auth-service/internal/database"
	"auth-service/internal/discovery"
	"auth-service/internal/secrets"
	"auth-service/internal/server"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/gorm"
)

type App struct {
	cfg config.Config
	server *http.Server
	db *gorm.DB
	consul *discovery.ConsulClient
}

func New(cfg config.Config) (*App, error) {
	vaultClient, err := secrets.NewVaultClient(cfg.Vault)

	if err != nil {
		return nil, err
	}

	//here, I wanna let backend app connects again because eevery 5 minutes vault rotates secrets
	db, err := database.NewPostgres(cfg.Database, vaultClient)

	if err != nil {
		return nil, err
	}

	router := server.NewRouter(db)

	httpServer := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Service.Port),
		Handler: router,
	}

	consulClient, err := discovery.Register(cfg.Service, cfg.Consul)

	if err != nil {
		return nil, err
	}

	return &App{
		cfg: cfg,
		db: db,
		server: httpServer,
		consul: consulClient,
	}, nil
}

func (a *App) Run() {
	go func() {
		log.Printf("service running on port %d", a.cfg.Service.Port)

		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	} ()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()

	a.server.Shutdown(ctx)

	sqlDB, _ := a.db.DB()
	sqlDB.Close()

	discovery.Deregister(a.consul) //error here

	log.Println("shutdown complete")
}