package server

import (
	"finance-service/internal/account"
	"finance-service/internal/invoice"
	"finance-service/internal/journal"
	"finance-service/internal/payment"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	accountHandler *account.Handler,
	invoiceHandler *invoice.Handler,
	journalHandler *journal.Handler,
	paymentHandler *payment.Handler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)

	financeG := router.Group("/api")

	accountHandler.RegisterRoutes(financeG)
	invoiceHandler.RegisterRoutes(financeG)
	journalHandler.RegisterRoutes(financeG)
	paymentHandler.RegisterRoutes(financeG)
	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
