package main

import (
	"context"

	appconfig "aziz.dev/gateway/internal/config"
	"aziz.dev/gateway/internal/middleware"
	"aziz.dev/gateway/internal/proxy"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
)

func main() {
	app.Main("gateway", run)
}

func run(ctx context.Context, cfg *appconfig.AppConfig) error {
	// authServiceAddr := "http://auth:8081"
	// inventoryServiceAddr := "http://inventory:8082"
	// salesServiceAddr := "http://sales:8083"
	// financeServiceAddr := "http://finance:8084"
	authServiceAddr := "http://localhost:8081"
	inventoryServiceAddr := "http://localhost:8082"
	salesServiceAddr := "http://localhost:8083"
	financeServiceAddr := "http://finance:8084"

	router := httpserver.NewRouter("/health")

	// auth-service
	auth := router.Group("/api/auth")
	auth.POST("/login", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/logout", middleware.AccessTokenMiddleware(&cfg.JWT), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	
	users := router.Group("/api/users")
	users.GET("/", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/me", middleware.AccessTokenMiddleware(&cfg.JWT), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.POST("/", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/:id", middleware.AccessTokenMiddleware(&cfg.JWT), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/:id/password", middleware.AccessTokenMiddleware(&cfg.JWT), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.DELETE("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))

	// inventory-service
	products := router.Group("/api/products")
	products.GET("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	products.GET("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	products.POST("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	products.PUT("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	products.DELETE("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))

	stocks := router.Group("/api/stocks")
	stocks.GET("/:sku", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stocks.GET("/:sku/movements", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stocks.GET("/low-stock", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stocks.POST("/movements", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))

	// sales-service
	customers := router.Group("/api/customers")
	customers.GET("/", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.GET("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.GET("/:id/orders", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.GET("/:id/stats", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.POST("/", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.PUT("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.PATCH("/:id/status", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))
	customers.DELETE("/:id", proxy.ReverseProxy("/api/customers", "/api/customers", salesServiceAddr))

	orders := router.Group("/api/orders")
	orders.GET("/", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.GET("/:id", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.POST("/", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.POST("/:id/actions", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.PUT("/:id", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.DELETE("/:id", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.POST("/:id/items", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.PUT("/:id/items/:itemId", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))
	orders.DELETE("/:id/items/:itemId", proxy.ReverseProxy("/api/orders", "/api/orders", salesServiceAddr))

	// finance-service
	accounts := router.Group("/api/accounts")
	accounts.GET("/", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	accounts.GET("/:id", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))
	accounts.GET("/:id/transactions", proxy.ReverseProxy("/api/accounts", "/api/accounts", financeServiceAddr))

	payments := router.Group("/api/payments")
	payments.GET("/", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	payments.GET("/:id", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	payments.POST("/", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))
	payments.POST("/:id/refund", proxy.ReverseProxy("/api/payments", "/api/payments", financeServiceAddr))

	invoices := router.Group("/api/invoices")
	invoices.GET("/", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	invoices.GET("/:id", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	invoices.GET("/:id/pdf", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	invoices.POST("/", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	invoices.POST("/:id/actions", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))
	invoices.PATCH("/:id", proxy.ReverseProxy("/api/invoices", "/api/invoices", financeServiceAddr))

	return httpserver.Run(ctx, "gateway", cfg.Service.Port, router)
}