package server

import (
	"auth-service/internal/auth"
	"auth-service/internal/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	authHandler *auth.Handler,
	userHandler *user.Handler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)

	authG := router.Group("/api/auth")
	usersG := router.Group("/api/users")

	authHandler.RegisterRoutes(authG)
	userHandler.RegisterRoutes(usersG)
	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
