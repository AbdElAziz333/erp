package order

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
	orders := r.Group("/orders")

	// List all orders (filter by ?status=&customerId=&dateFrom=&dateTo=&page=&size=)
	orders.GET("/", h.GetAll)

	// Get a single order by ID
	orders.GET("/:id", h.GetByID)

	// Create a new order (starts in DRAFT status)
	orders.POST("/", h.Create)

	// Order actions: submit, approve, reject, cancel
	orders.POST("/:id/actions", h.Actions)

	// Update order details (DRAFT orders only)
	orders.PUT("/:id", h.Update)

	// Delete order (DRAFT orders only)
	orders.DELETE("/:id", h.Delete)

	// Add a new line item (DRAFT orders only)
	orders.POST("/:id/items", h.AddItem)

	// Update a line item: quantity, unit price, discount (DRAFT orders only)
	orders.PUT("/:id/items/:itemId", h.UpdateItem)

	// Remove a line item (DRAFT orders only)
	orders.DELETE("/:id/items/:itemId", h.DeleteItem)
}

func (h *Handler) GetAll(ctx *gin.Context) {
	res, err := h.service.GetAll(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to fetch orders: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Fetched orders successfully", res))
}

func (h *Handler) GetByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid order ID: "+err.Error()))
		return
	}
	res, err := h.service.GetByID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, util.Error("Order not found: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Fetched order successfully", res))
}

func (h *Handler) Create(ctx *gin.Context) {
	var req CreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid request: "+err.Error()))
		return
	}
	res, err := h.service.Create(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to create order: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusCreated, util.Success("Created order successfully", res))
}

func (h *Handler) Actions(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, util.Success[any]("Action not implemented", nil))
}

func (h *Handler) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid order ID: "+err.Error()))
		return
	}
	var req UpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid request: "+err.Error()))
		return
	}
	res, err := h.service.Update(ctx, id, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to update order: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success("Updated order successfully", res))
}

func (h *Handler) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("Invalid order ID: "+err.Error()))
		return
	}
	err = h.service.Delete(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("Failed to delete order: "+err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, util.Success[any]("Deleted order successfully", nil))
}

func (h *Handler) AddItem(ctx *gin.Context) {

	ctx.JSON(http.StatusCreated, util.Success("Created order successfully", ""))
}

func (h *Handler) UpdateItem(ctx *gin.Context) {

	ctx.JSON(http.StatusCreated, util.Success("Created order successfully", ""))
}

func (h *Handler) DeleteItem(ctx *gin.Context) {

	ctx.JSON(http.StatusCreated, util.Success("Created order successfully", ""))
}