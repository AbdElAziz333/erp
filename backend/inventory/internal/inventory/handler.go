package inventory

import (
	"errors"
	"net/http"

	"aziz.dev/pkg/util"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	productRoutes := r.Group("/products")
	stockRoutes := r.Group("/stocks")

	productRoutes.GET("/", h.GetProducts)
	productRoutes.GET("/:id", h.GetProductById)
	productRoutes.POST("", h.CreateProduct)
	productRoutes.PUT("/:id", h.UpdateProduct)
	productRoutes.DELETE("/:id", h.DeleteProduct)
	
	stockRoutes.GET("/:sku", h.GetSKU)
	stockRoutes.GET("/:sku/movements", h.GetSKULedger)
	stockRoutes.GET("/low-stock", h.LowStock)
	stockRoutes.POST("/movements", h.Movements)
}

func (h *Handler) GetProducts(ctx *gin.Context) {
	products, err := h.service.GetProducts(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch products"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("fetched products successfully", products))
}

func (h *Handler) GetProductById(ctx *gin.Context) {
	productID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid product id"))
		return
	}

	product, err := h.service.GetProductById(ctx, productID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			ctx.JSON(http.StatusNotFound, util.Error("product not found"))
			return
		}

		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch product"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("fetched product successfully", product))
}

func (h *Handler) CreateProduct(ctx *gin.Context) {
	userId := ctx.GetHeader("User-Id")
	if userId == "" {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid user id"))
		return
	}

	var req CreateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to read body"))
		return
	}

	product, err := h.service.CreateProduct(ctx, &req, userId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to create product"))
		return
	}

	ctx.JSON(http.StatusAccepted, util.Success("added product successfully", product))
}

func (h *Handler) UpdateProduct(ctx *gin.Context) {
	userId := ctx.GetHeader("User-Id")
	if userId == "" {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid user id"))
		return
	}

	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid product id"))
		return
	}

	var req UpdateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to read body"))
		return
	}

	err = h.service.UpdateProduct(ctx, id, &req, userId)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			ctx.JSON(http.StatusNotFound, util.Error("product not found"))
			return
		}
		ctx.JSON(http.StatusBadRequest, util.Error("failed to update product: "+err.Error()))
		return
	}

	ctx.JSON(http.StatusAccepted, util.Success("updated product successfully", ""))
}

func (h *Handler) DeleteProduct(ctx *gin.Context) {
	userId := ctx.GetHeader("User-Id")
	if userId == "" {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid user id"))
		return
	}


	ctx.JSON(http.StatusAccepted, util.Success("updated product successfully", ""))
}

func (h *Handler) GetSKU(ctx *gin.Context) {
	sku := ctx.Param("sku")
	stock, err := h.service.GetSKU(ctx, sku)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			ctx.JSON(http.StatusNotFound, util.Error("sku not found"))
			return
		}
		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch stock"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("fetched stock successfully", stock))
}

func (h *Handler) GetSKULedger(ctx *gin.Context) {
	sku := ctx.Param("sku")
	ledger, err := h.service.GetSKULedger(ctx, sku)

	if err != nil {
		if errors.Is(err, ErrNotFound) {
			ctx.JSON(http.StatusNotFound, util.Error("sku not found"))
			return
		}
		
		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch ledger"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("fetched ledger successfully", ledger))
}

func (h *Handler) LowStock(ctx *gin.Context) {
	items, err := h.service.LowStock(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, util.Error("failed to fetch low stock items"))
		return
	}

	ctx.JSON(http.StatusOK, util.Success("fetched low stock items", items))
}

func (h *Handler) Movements(ctx *gin.Context) {
	userId := ctx.GetHeader("User-Id")
	if userId == "" {
		ctx.JSON(http.StatusBadRequest, util.Error("invalid user id"))
		return
	}

	var req ReleaseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, util.Error("failed to read body"))
		return
	}

	err := h.service.ReleaseStock(ctx, &req, userId)
	if err != nil {
		h.respondStockError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, util.Success("released reserved stock successfully", ""))
}

func (h *Handler) respondStockError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		ctx.JSON(http.StatusNotFound, util.Error("sku or stock not found"))
	case errors.Is(err, ErrInsufficientAvailable):
		ctx.JSON(http.StatusConflict, util.Error(err.Error()))
	case errors.Is(err, ErrInsufficientReserved):
		ctx.JSON(http.StatusConflict, util.Error(err.Error()))
	case errors.Is(err, ErrInvalidQuantity):
		ctx.JSON(http.StatusBadRequest, util.Error(err.Error()))
	case errors.Is(err, ErrInvalidStockState):
		ctx.JSON(http.StatusConflict, util.Error(err.Error()))
	case errors.Is(err, gorm.ErrRecordNotFound):
		ctx.JSON(http.StatusNotFound, util.Error("not found"))
	default:
		ctx.JSON(http.StatusInternalServerError, util.Error("operation failed"))
	}
}
