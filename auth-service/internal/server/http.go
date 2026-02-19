package server

import (
	"auth-service/internal/security"
	"auth-service/internal/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(userHandler *user.Handler, jwtService *security.JWTService) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)

	authMiddleware := AuthMiddleware(jwtService)

	users := router.Group("/users")
	userHandler.RegisterRoutes(users, authMiddleware)
	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
