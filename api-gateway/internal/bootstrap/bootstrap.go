package bootstrap

import (
	"api-gateway/internal/app"
	"api-gateway/internal/config"
	"api-gateway/internal/configloader"
	"api-gateway/internal/discovery"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/secrets"

	"github.com/gin-gonic/gin"
)

func New() (*app.App, error) {
	serviceName, servicePort, consulAddr := configloader.LoadEnv()

	consulClient, err := discovery.NewConsulClient(consulAddr)
	if err != nil {
		return nil, err
	}

	cfg, err := configloader.LoadFromConsul(consulClient)
	if err != nil {
		return nil, err
	}

	cfg.Service = config.ServiceConfig{
		Name: serviceName,
		Port: servicePort,
	}
	cfg.Consul = config.ConsulConfig{
		Addr: consulAddr,
	}

	vaultClient, err := secrets.NewVaultClient(cfg.Vault)
	if err != nil {
		return nil, err
	}

	jwtCreds, err := secrets.GetJwtCred(vaultClient)
	if err != nil {
		return nil, err
	}

	authServiceAddr, err := discovery.ResolveService(consulClient, "auth-service")
	if err != nil {
		return nil, err
	}

	router := gin.Default()

	auth := router.Group("/api/auth")
	auth.POST("/signup", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/login", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))

	auth.POST("/refresh", middleware.RefreshTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	auth.POST("/logout", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))

	users := router.Group("/api/users")
	users.GET("/current", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	//users.GET("/", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	//users.GET("/:id", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.GET("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/update/properties", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.PATCH("/update/password", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	//users.DELETE("/:id", middleware.AccessTokenMiddleware(jwtCreds), proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))
	users.DELETE("/:id", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))

	// router.Any("/api/auth/*path", proxy.ReverseProxy("/api/auth", "/api/auth", authServiceAddr))
	// router.Any("/api/users/*path", proxy.ReverseProxy("/api/users", "/api/users", authServiceAddr))

	// protected := router.Group("/api/auth")
	// protected.Use(middleware.AuthMiddleware(jwtCreds))

	return app.New(app.Dependencies{
		Config:       *cfg,
		ConsulClient: consulClient,
		Router:       router,
	})
}
