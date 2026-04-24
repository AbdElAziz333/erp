package customer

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
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	customers := r.Group("/customers")

	customers.GET("/", h.GetAll)
	customers.GET("/:id", h.GetById)
	customers.GET("/stats", h.GetStats)
	customers.POST("/", h.Create)
	customers.PUT("/:id", h.Update)
	customers.PATCH("/:id/toggle", h.ToggleStats)
	customers.DELETE("/:id", h.Delete)
}

func (h *Handler) GetAll(ctx *gin.Context) {
	res, err := h.service.GetAll(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to fetch customers: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Fetched customers successfully", res))
}

func (h *Handler) GetById(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid customer ID: "+err.Error()))
		return
	}

	res, err := h.service.GetById(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, util.Error("Customer not found: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Fetched customer successfully", res))
}

func (h *Handler) GetStats(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, util.Success[any]("Stats not implemented", nil))
}

func (h *Handler) Create(ctx *gin.Context) {
	var req CreateCustomerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid request: "+err.Error()))
		return
	}

	res, err := h.service.Create(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to create customer: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusCreated, util.Success("Created customer successfully", res))
}

func (h *Handler) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid customer ID: "+err.Error()))
		return
	}

	var req UpdateCustomerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid request: "+err.Error()))
		return
	}

	res, err := h.service.Update(ctx, id, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to update customer: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Updated customer successfully", res))
}

func (h *Handler) ToggleStats(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, util.Success[any]("Toggle stats not implemented", nil))
}

func (h *Handler) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid customer ID: "+err.Error()))
		return
	}

	err = h.service.Delete(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to delete customer: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success[any]("Deleted customer successfully", nil))
}
