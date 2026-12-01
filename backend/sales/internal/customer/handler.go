package customer

import (
	"aziz.dev/pkg/util"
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

	//List all customers (filter by ?name=&email=&status=&page=&size=)
	customers.GET("/", h.GetAll)

	//Get a customer by ID
	customers.GET("/:id", h.GetByID)

	//Get a customer's stats
	customers.GET("/:id/stats", h.GetStats)

	//Get a customer's orders
	customers.GET("/:id/orders", h.GetOrders)

	//Create a new customer
	customers.POST("/", h.Create)

	//Full update of customer details
	customers.PUT("/:id", h.Update)

	//Toggle customer status: ACTIVE | INACTIVE | BLOCKED
	customers.PATCH("/:id/status", h.ToggleStats)

	//Soft delete (flags as deleted, preserves referential integrity with finance-service)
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

func (h *Handler) GetByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid customer ID: "+err.Error()))
		return
	}

	res, err := h.service.GetByID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, util.Error("Customer not found: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Fetched customer successfully", res))
}

func (h *Handler) GetStats(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, util.Success[any]("Stats not implemented", nil))
}

func (h *Handler) GetOrders(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, util.Success[any]("Orders not implemented", nil))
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
