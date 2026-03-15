package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	routes := r.Group("")

	routes.POST("/signup", h.Signup)
	routes.POST("/verify-otp", h.VerifyOTP)
	routes.POST("/login", h.Login)
	routes.POST("/refresh", h.RefreshToken)
	routes.POST("/logout", h.Logout)
}

func (h *Handler) Signup(ctx *gin.Context) {
	var r SignupRequest

	if ctx.Bind(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to read body",
		})

		return
	}

	userId, err := h.service.Signup(ctx, &r)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})

		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": "User ID: " + string(userId),
	})
}

func (h *Handler) VerifyOTP(ctx *gin.Context) {
	var r VerifyOTPRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
	}

	err := h.service.VerifyOTP(ctx, &r)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
	}
}

func (h *Handler) Login(ctx *gin.Context) {
	var r LoginRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	response, err := h.service.Login(ctx, &r)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.SetSameSite(http.SameSiteStrictMode)
	ctx.SetCookie(
		"refresh_token",
		response.RefreshToken,
		3600 * 24 * 7, // 7 days
		"/",
		"",
		false, // Set to true if using HTTPS
		true,  // HttpOnly
	)

	ctx.Header("Authorization", "Bearer "+response.AccessToken)
	// ctx.Header("Access-Control-Expose-headers", "Authorization")

	ctx.JSON(http.StatusOK, gin.H{
		"user": response.User,
	})
}

func (h *Handler) Logout(ctx *gin.Context) {
	ctx.SetCookie("refresh_token", "", -1, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

func (h *Handler) RefreshToken(ctx *gin.Context) {
	cookie, err := ctx.Cookie("refresh_token")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "Refresh token missing",
		})
		return
	}

	response, err := h.service.RefreshToken(ctx, cookie)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.SetCookie(
		"refresh_token",
		response.RefreshToken,
		3600*24*7,
		"/",
		"",
		false,
		true,
	)

	ctx.Header("Authorization", "Bearer "+response.AccessToken)
	ctx.JSON(http.StatusOK, gin.H{"message": "token refreshed"})
}
