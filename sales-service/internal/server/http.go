package server

import (
	"sales-service/internal/customer"
	"sales-service/internal/order"

	"github.com/gin-gonic/gin"
)

func NewRouter(customerHandler *customer.Handler, orderHandler *order.Handler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")

	customerHandler.RegisterRoutes(api)
	orderHandler.RegisterRoutes(api)

	return r
}
