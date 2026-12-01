package server

import (
	"aziz.dev/auth/internal/user"

	"aziz.dev/pkg/httpserver"
	"github.com/gin-gonic/gin"
)

func NewRouter(
	userHandler *user.Handler,
) *gin.Engine {
	router := httpserver.NewRouter("/health")
	router.HandleMethodNotAllowed = true

	// authG := router.Group("/api/auth")
	// usersG := router.Group("/api/users")
	userG := router.Group("/api")

	// authHandler.RegisterRoutes(authG)
	userHandler.RegisterRoutes(userG)
	return router
}