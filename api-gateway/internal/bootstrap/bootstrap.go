package bootstrap

import (
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"context"
	"erp/pkg/app"
	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/etcd"
	"erp/pkg/vault"
	"fmt"

	"github.com/gin-gonic/gin"
)

func New() (*app.App, error) {
	ctx := context.Background()
	serviceName, servicePort, etcdAddr := configloader.LoadEnv()

	registry, err := etcd.New([]string{etcdAddr})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize registry: %w", err)
	}

	cfg, err := configloader.LoadFromEtcd(serviceName, registry, configloader.WithVault())
	if err != nil {
		return nil, fmt.Errorf("failed to load config from etcd: %w", err)
	}

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}
	cfg.Etcd = config.EtcdConfig{
		Addr: etcdAddr,
	}

	vClient, _ := vault.NewClient(cfg.Vault)

	// Retrieve the JWT secrets used by the auth-service to correctly validate tokens
	jwtCreds, err := vClient.GetJWTCreds(ctx, "auth-service")

	authServiceAddr, err := registry.Resolve("auth-service")
	if err != nil {
		return nil, err
	}

	// inventoryServiceAddr, err := registry.Resolve("inventory-service")
	// if err != nil {
	// 	return nil, err
	// }

	// salesServiceAddr, err := registry.Resolve("sales-service")
	// if err != nil {
	// 	return nil, err
	// }

	// financeServiceAddr, err := registry.Resolve("finance-service")
	// if err != nil {
	// 	return nil, err
	// }

	router := gin.Default()

	// auth-service
	auth := router.Group("/api/auth")
	auth.POST("/login", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/logout", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/update-password", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/forgot-password", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/reset-password", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))

	users := router.Group("/api/users")
	users.GET("/", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/me", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/:id", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.DELETE("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))

	// inventory-service
	// products := router.Group("/api/products")
	// products.GET("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	// products.GET("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	// products.POST("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	// products.PUT("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))

	// stocks := router.Group("/api/stocks")
	// stocks.GET("/:sku", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.GET("/:sku/ledger", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.GET("/low-stock", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.POST("/reserve", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.POST("/adjust", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.POST("/receive", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.POST("/commit", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	// stocks.POST("/release", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))

	// // sales-service
	// customers := router.Group("/api/customers")
	// customers.GET("/", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.GET("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.GET("/:id/orders", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.GET("/:id/insights", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.POST("/", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.PUT("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.PATCH("/:id/status", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	// customers.DELETE("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))

	// orders := router.Group("/api/orders")
	// orders.GET("/", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.GET("/:id", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.GET("/:id/invoice", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.GET("/:id/items", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/{id}/confirm", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/{id}/cancel", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/{id}/fulfill", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/{id}/invoice", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.POST("/{id}/items", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.PATCH("/:id", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.PUT("/:id/items/{itemId}", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	// orders.DELETE("/:id/items/{itemId}", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))

	// // finance-service
	// accounts := router.Group("/api/accounts")
	// accounts.GET("/", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	// accounts.GET("/:id", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	// accounts.POST("/", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	// accounts.PUT("/:id", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	// accounts.DELETE("/:id", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))

	// payments := router.Group("/api/payments")
	// payments.GET("/", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.GET("/:id", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.GET("/:id/receipt", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.POST("/", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.POST("/:id/refund", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.POST("/:id/cancel", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	// payments.PATCH("/:id/status", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))

	// invoices := router.Group("/api/invoices")
	// invoices.GET("/", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.GET("/:id", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.GET("/:id/pdf", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.GET("/:id/payments", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.POST("/", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.POST("/:id/issue", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.POST("/:id/cancel", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.PATCH("/:id", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	// invoices.DELETE("/:id", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))

	// journalEntries := router.Group("/api/journal-entries")
	// journalEntries.GET("/", proxy.ReverseProxy("/api/journal-entries", "/api/journal-entries", financeServiceAddr))
	// journalEntries.GET("/:id", proxy.ReverseProxy("/api/journal-entries", "/api/journal-entries", financeServiceAddr))
	// journalEntries.POST("/", proxy.ReverseProxy("/api/journal-entries", "/api/journal-entries", financeServiceAddr))
	// journalEntries.POST("/:id/reverse", proxy.ReverseProxy("/api/journal-entries", "/api/journal-entries", financeServiceAddr))
	// journalEntries.POST("/:id/void", proxy.ReverseProxy("/api/journal-entries", "/api/journal-entries", financeServiceAddr))

	return app.New(cfg.Service.Port, router, registry), nil
}
