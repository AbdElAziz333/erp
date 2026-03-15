package middleware

import (
	"api-gateway/internal/auth"
	"erp/pkg/vault"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AccessTokenMiddleware(creds *vault.JWTCred) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing access token"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid auth header"})
			return
		}

		claims, err := auth.ValidateAccessToken(parts[1], creds.AccessTokenSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired access token"})
			return
		}
		
		c.Request.Header.Set("User-ID", fmt.Sprintf("%d", claims.UserID))
		c.Request.Header.Set("User-Role", claims.Role)

		c.Next()
	}
}

func RefreshTokenMiddleware(creds *vault.JWTCred) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("refresh_token")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
			return
		}

		claims, err := auth.ValidateRefreshToken(cookie, creds.RefreshTokenSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
			return
		}

		c.Request.Header.Set("User-ID", fmt.Sprintf("%d", claims.UserID))
		c.Request.Header.Set("User-Role", claims.Role)
		c.Request.Header.Set("Refresh-Token", cookie)

		c.Next()
	}
}
