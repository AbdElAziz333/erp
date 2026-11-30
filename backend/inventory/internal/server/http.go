package server

import (
	"inventory-service/internal/inventory"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	inventoryHandler *inventory.Handler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)

	inventoryG := router.Group("/api")
	// productG := router.Group("/api/product")
	// stockG := router.Group("/api/stock")

	inventoryHandler.RegisterRoutes(inventoryG)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
