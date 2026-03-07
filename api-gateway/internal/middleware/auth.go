package middleware

import (
	"api-gateway/internal/auth"
	"api-gateway/internal/secrets"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AccessTokenMiddleware(creds *secrets.JwtCred) gin.HandlerFunc {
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

func RefreshTokenMiddleware(creds *secrets.JwtCred) gin.HandlerFunc {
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

//		// response, err := http.Post("http://auth-service:8081/api/auth/refresh", )
		// if err != nil {
		// 	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to refresh token"})
		// 	return
		// }
		
		// defer response.Body.Close()

		// if response.StatusCode != http.StatusOK {
		// 	c.AbortWithStatusJSON(response.StatusCode, gin.H{"error": "failed to refresh token"})
		// 	return
		// }
		
		// var responseBody map[string]string
		// if err := json.NewDecoder(response.Body).Decode(&responseBody); err != nil {
		// 	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to decode response"})
		// 	return
		// }

		// c.Set("User-ID", responseBody["userID"])
		// c.Set("User-Role", responseBody["role"])

		// c.SetCookie("refresh_token", responseBody["refresh_token"], 3600*24*7, "/", "", false, true)
		// c.Header("Authorization", "Bearer " + responseBody["access_token"])
		// c.JSON(http.StatusOK, gin.H{"message": "token refreshed"})
		// c.Next()

// func AuthMiddleware(creds *secrets.JwtCred) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		authHeader := c.GetHeader("Authorization")
// 		if authHeader == "" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing access token"})
// 			return
// 		}

// 		parts := strings.SplitN(authHeader, " ", 2)
// 		if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid auth header"})
// 			return
// 		}

// 		claims, err := auth.ValidateAccessToken(parts[1], creds.AccessTokenSecret)
// 		if err != nil {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired access token"})
// 			return
// 		}

// 		c.Set("userID", claims.UserID)
// 		c.Set("role", claims.Role)

// 		c.Next()
// 	}
// }
