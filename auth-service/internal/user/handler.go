package user

import (
	"erp/pkg/util"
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
	userRoutes := r.Group("/users")

	authRoutes.POST("/login", h.Login)
	authRoutes.POST("/logout", h.Logout)
	authRoutes.PATCH("/update-password", h.UpdatePassword)
	authRoutes.POST("/forgot-password", h.ForgotPassword)
	authRoutes.POST("/reset-password", h.ResetPassword)

	userRoutes.GET("/", h.GetUsers)
	userRoutes.GET("/:id", h.GetById)
	userRoutes.GET("/me", h.GetCurrent)
	userRoutes.POST("/", h.Create)
	userRoutes.PATCH("/:id", h.UpdateProperties)
	userRoutes.DELETE("/:id", h.Delete)
}

func (h *Handler) Login(ctx *gin.Context) {
	var r LoginRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))

		return
	}

	response, err := h.service.Login(ctx, &r)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error(err.Error()))

		return
	}

	ctx.SetSameSite(http.SameSiteStrictMode)
	ctx.SetCookie(
		"access_token",
		response.AccessToken,
		3600*24*7, // 7 days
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

func (h *Handler) UpdatePassword(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error("Invalid user ID"))
		return
	}

	var r UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) ForgotPassword(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error("Invalid user ID"))
		return
	}

	var r UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) ResetPassword(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error("Invalid user ID"))
		return
	}

	var r UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) GetUsers(ctx *gin.Context) {
	users, err := h.service.GetAll(ctx.Request.Context())

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, users)
}

func (h *Handler) GetById(ctx *gin.Context) {
	userID := ctx.Param("id")

	userIDStr, err := uuid.Parse(userID)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid id"))
		return
	}

	user, err := h.service.GetById(ctx.Request.Context(), userIDStr)

	if err != nil {
		ctx.JSON(http.StatusNotFound, util.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User fetched successfully",
		"data":    user,
	})
}

func (h *Handler) GetCurrent(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error("Invalid user ID"))
		return
	}

	user, err := h.service.GetCurrent(ctx, userIDStr)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, user)
}

func (h *Handler) Create(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error("Invalid user ID"))
		return
	}

	user, err := h.service.GetCurrent(ctx, userIDStr)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateProperties(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, util.Error("User not authenticated"))
		return
	}

	userIDStr, err := uuid.Parse(userID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, util.Error(err.Error()))
		return
	}

	var r UpdatePropertiesRequest

	if err := ctx.ShouldBindJSON(&r); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}

	if err := h.service.UpdateProperties(ctx.Request.Context(), userIDStr, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) Delete(ctx *gin.Context) {
	userID := ctx.Param("id")

	userIDStr, err := uuid.Parse(userID)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}

	if err := h.service.Delete(ctx.Request.Context(), userIDStr); err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}

	ctx.Status(http.StatusNoContent)
}
