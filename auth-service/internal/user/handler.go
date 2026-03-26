package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	authRoutes := r.Group("/auth")
	userRoutes := r.Group("/user")

	authRoutes.POST("/signup", h.Signup)
	authRoutes.POST("/verify-otp", h.VerifyOTP)
	authRoutes.POST("/login", h.Login)
	authRoutes.POST("/refresh", h.RefreshToken)
	authRoutes.POST("/logout", h.Logout)

	userRoutes.GET("/current", h.GetCurrent)
	userRoutes.GET("/", h.GetUsers)
	userRoutes.GET("/:id", h.GetById)
	userRoutes.PATCH("/update/properties", h.UpdateProperties)
	userRoutes.PATCH("/update/password", h.UpdatePassword)
	userRoutes.DELETE("/:id", h.DeleteUser)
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
		"success": "User ID: " + userId.String(),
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


func (h *Handler) GetCurrent(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.service.GetCurrentUser(ctx, userIDStr)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

func (h *Handler) GetUsers(ctx *gin.Context) {
	users, err := h.service.GetAll(ctx.Request.Context())

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, users)
}

func (h *Handler) GetById(ctx *gin.Context) {
	userID := ctx.Param("id")

	userIDStr, err := uuid.Parse(userID)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	user, err := h.service.GetById(ctx.Request.Context(), userIDStr)

	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User fetched successfully",
		"data":    user,
	})
}

func (h *Handler) UpdateProperties(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	var r UpdatePropertiesRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "make sure all data are valid",
		})
	}

	if err := h.service.UpdateProperties(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "some error happened while updating user properties, try again later.",
		})
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) UpdatePassword(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	var r UpdatePasswordRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "make sure the old password is correct",
		})
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "error happened while updating user password, try again later.",
		})
	}
	
	ctx.Status(http.StatusOK)
}

func (h *Handler) DeleteUser(ctx *gin.Context) {
	userID := ctx.Param("id")

	userIDStr, err := uuid.Parse(userID)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Delete(ctx.Request.Context(), userIDStr); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
