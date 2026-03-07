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

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	routes := r.Group("")

	routes.GET("/current", h.GetCurrentUser)
	routes.GET("/", h.GetUsers)
	routes.GET("/:id", h.GetUserById)
	routes.PATCH("/update/properties", h.UpdateProperties)
	routes.PATCH("/update/password", h.UpdatePassword)
	routes.DELETE("/:id", h.DeleteUser)
}

func (h *Handler) GetCurrentUser(ctx *gin.Context) {
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDInt, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.service.GetCurrentUser(ctx, userIDInt)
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
	userID := ctx.Request.Header.Get("User-ID")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDInt, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "login first",
		})
	}

	var r UpdatePropertiesRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "make sure all data are valid",
		})
	}

	if err := h.service.UpdateProperties(ctx.Request.Context(), userIDInt, &r); err != nil {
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

	userIDInt, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
		return
	}

	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "login first",
		})
	}

	var r UpdatePasswordRequest

	if ctx.ShouldBindJSON(&r) != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "make sure the old password is correct",
		})
	}

	if err := h.service.UpdatePassword(ctx.Request.Context(), userIDInt, &r); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "error happened while updating user password, try again later.",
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
