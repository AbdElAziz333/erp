package inventory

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
	router := r.Group("")
	router.GET("/products", h.GetProducts)
	router.GET("/products/:id", h.GetProductById)
	router.POST("/products", h.CreateProduct)
	router.PUT("/products/:id", h.UpdateProduct)

	//Checks current availability.CV Tip: Make sure this returns available_quantity (Calculated as $Total - Reserved$).
	router.GET("/stocks/:sku", h.GetSKUs)

	//Returns the history of movements for a specific item. This is great for debugging "Where did our 50 units go?"
	router.GET("/stocks/:sku/ledger", h.GetSKULedger)

	//Critical for ERP. When the Sales Service starts an order, it calls this to "lock" items so they aren't sold twice.
	router.POST("/stocks/reserve", h.Reserve)

	//Used for manual overrides (e.g., "Found 5 broken items in the warehouse").
	//Logic: This must create an entry in your stock_ledger table.

	router.POST("/stocks/adjust")

	router.GET("/stocks/low-stock", h.LowStock)
	router.POST("/stocks/receive", h.StockReceive)
	router.POST("/stocks/commit", h.CommitStock)
}

func (h *Handler) GetProducts(ctx *gin.Context) {
	products, err := h.service.GetProducts(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch products"))
		return
	}
	
	ctx.JSON(http.StatusOK, util.Success("products fetched successfully", products))
}

func (h *Handler) GetProductById(ctx *gin.Context) {
	productId, err := uuid.Parse(ctx.Param("productId"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("invalid product id"))
		return
	}

	product, err := h.service.GetProductById(ctx, productId)
	if err != nil {
		ctx.JSON(http.StatusNotFound, util.Error("product not found"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("product fetched successfully", product))
}

func (h *Handler) CreateProduct(ctx *gin.Context) {
	var r CreateProductRequest

	if ctx.Bind(&r) != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to read body"))
		return
	}

	productId, err := h.service.CreateProduct(ctx, &r)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to create product"))
		return
	}

	ctx.JSON(http.StatusAccepted, util.Success("added product successfully", productId))
}

func (h *Handler) UpdateProduct(ctx *gin.Context) {
	var r UpdateProductRequest

	if ctx.Bind(&r) != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to read body"))
		return
	}

	err := h.service.UpdateProduct(ctx, &r)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to update product" + err.Error()))
		return
	}

	ctx.JSON(http.StatusAccepted, util.Success("updated product successfully", ""))
}

// Available = total - reserved
func (h *Handler) GetSKUs(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}

func (h *Handler) GetSKULedger(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}

func (h *Handler) Reserve(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}

func (h *Handler) LowStock(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}

func (h *Handler) StockReceive(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}

func (h *Handler) CommitStock(ctx *gin.Context) {
	ctx.JSON(http.StatusAccepted, util.Success("", ""))
}
