package server

import (
	"aziz.dev/inventory/internal/inventory"
	
	"aziz.dev/pkg/httpserver"
	"github.com/gin-gonic/gin"
)

func NewRouter(
	inventoryHandler *inventory.Handler,
) *gin.Engine {
	router := httpserver.NewRouter("/health")

	inventoryG := router.Group("/api")
	// productG := router.Group("/api/product")
	// stockG := router.Group("/api/stock")

	inventoryHandler.RegisterRoutes(inventoryG)

	return router
}
