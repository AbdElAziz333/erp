package server

import (
	"aziz.dev/finance/internal/account"
	"aziz.dev/finance/internal/invoice"
	"aziz.dev/finance/internal/journal"
	"aziz.dev/finance/internal/payment"

	"aziz.dev/pkg/httpserver"
	"github.com/gin-gonic/gin"
)

func NewRouter(
	accountHandler *account.Handler,
	invoiceHandler *invoice.Handler,
	journalHandler *journal.Handler,
	paymentHandler *payment.Handler,
) *gin.Engine {
	router := httpserver.NewRouter("/health")
	router.HandleMethodNotAllowed = true

	financeG := router.Group("/api")

	accountHandler.RegisterRoutes(financeG)
	invoiceHandler.RegisterRoutes(financeG)
	journalHandler.RegisterRoutes(financeG)
	paymentHandler.RegisterRoutes(financeG)
	return router
}