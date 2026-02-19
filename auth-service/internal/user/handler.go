package user

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// Public routes
	r.POST("/signup", h.Signup)
	r.POST("/login", h.Login)
	r.POST("/refresh", h.RefreshToken)

	// Protected routes
	protected := r.Group("")
	protected.Use(authMiddleware)
	{
		protected.POST("/logout", h.Logout)
		protected.GET("/current", h.GetCurrentUser)
		protected.GET("/", h.GetUsers)
		protected.GET("/:id", h.GetUserById)
		protected.PATCH("/update/properties", h.UpdateProperties)
		protected.PATCH("/update/password", h.UpdatePassword)
		protected.DELETE("/:id", h.DeleteUser)
	}
}

func (h *Handler) Signup(ctx *gin.Context) {
	var r SignupRequest

	if ctx.Bind(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to read body",
		})

		return
	}

	user, err := h.service.Signup(ctx, &r)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})

		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": "User " + user.FullName + " Signed in Successfully",
	})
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
		3600*24*7, // 7 days
		"/",
		"",
		false, // Set to true if using HTTPS
		true,  // HttpOnly
	)

	ctx.Header("Authorization", "Bearer "+response.AccessToken)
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

func (h *Handler) GetCurrentUser(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	user, err := h.service.GetCurrentUser(ctx, userID.(uint64))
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

func (h *Handler) GetUserById(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	user, err := h.service.GetById(ctx.Request.Context(), id)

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
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "pajalosta login first.",
		})
	}

	var r UpdatePropertiesRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "please make sure all data are valid.",
		})
	}

	if err := h.service.UpdateProperties(ctx.Request.Context(), id, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "some error happened while updating user properties, bitte try again later.",
		})
	}

	ctx.Status(http.StatusOK)
}

func (h *Handler) UpdatePassword(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "s'il te plait login first",
		})
	}

	var r UpdatePasswordRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "please make sure the old password are right",
		})
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), id, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "error happened while updating user password, s'il te plait try again later.",
		})
	}
	ctx.Status(http.StatusOK)
}

func (h *Handler) DeleteUser(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Delete(ctx.Request.Context(), id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
