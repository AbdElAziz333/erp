package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter() {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/health", healthHandler)
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "JSON"})
}