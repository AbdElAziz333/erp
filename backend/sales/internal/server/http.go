package server

import (
	"aziz.dev/pkg/httpserver"
	"aziz.dev/sales/internal/customer"
	"aziz.dev/sales/internal/order"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	customerHandler *customer.Handler,
	orderHandler *order.Handler,
	) *gin.Engine {
	r := httpserver.NewRouter("/health")

	api := r.Group("/api")

	customerHandler.RegisterRoutes(api)
	orderHandler.RegisterRoutes(api)

	return r
}