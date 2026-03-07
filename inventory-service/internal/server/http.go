package server

import (
	"inventory-service/internal/product"
	"inventory-service/internal/security"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(productHandler *product.Handler, jwtService *security.JWTService) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)

	authMiddleware := AuthMiddleware(jwtService)

	api := router.Group("/api/v1")
	api.Use(authMiddleware)

	productHandler.RegisterRoutes(api)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
