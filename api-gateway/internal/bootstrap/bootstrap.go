package bootstrap

import (
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"context"
	"erp/pkg/app"
	"erp/pkg/config"
	"erp/pkg/configloader"
	"erp/pkg/consul"
	"erp/pkg/vault"
	"fmt"

	"github.com/gin-gonic/gin"
)

func New() (*app.App, error) {
	ctx := context.Background()
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	registry, err := consul.New(consulAddr)
	if err != nil {
        return nil, fmt.Errorf("failed to initialize registry: %w", err)
    }

	cfg, err := configloader.LoadFromConsul(serviceName, registry, configloader.WithVault())
	if err != nil {
        return nil, fmt.Errorf("failed to load config from consul: %w", err)
    }

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}
	cfg.Consul = config.ConsulConfig{
		Addr: consulAddr,
	}

	vClient, _ := vault.NewClient(cfg.Vault)

	jwtCreds, err := vClient.GetJWTCreds(ctx, cfg.Service.Name)

	authServiceAddr, err := registry.Resolve("auth-service")
	if err != nil {
		return nil, err
	}

	inventoryServiceAddr, err := registry.Resolve("inventory-service")
	if err != nil {
		return nil, err
	}

	// salesServiceAddr, err := registry.Resolve("sales-service")
	// if err != nil {
	// 	return nil, err
	// }

	// financeServiceAddr, err := registry.Resolve("finance-service")
	// if err != nil {
	// 	return nil, err
	// }

	router := gin.Default()

	auth := router.Group("/api/auth")

	auth.POST("/signup", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/login", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))

	auth.POST("/refresh", middleware.RefreshTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/logout", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))

	users := router.Group("/api/users")
	users.GET("/current", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/update/properties", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/update/password", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.DELETE("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))

	product := router.Group("/api/products")

	product.GET("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	product.GET("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	product.POST("/", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))
	product.PUT("/:id", proxy.ReverseProxy("/api/products", "/api/products", inventoryServiceAddr))

	stock := router.Group("/api/stocks")

	stock.GET("/:sku", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stock.GET("/:sku/ledger", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stock.POST("/reserve", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))
	stock.POST("/adjust", proxy.ReverseProxy("/api/stocks", "/api/stocks", inventoryServiceAddr))

	return app.New(app.Dependencies{
		Config:       *cfg,
		ConsulRegistry: registry,
		Router:       router,
	})
}
