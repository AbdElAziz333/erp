package product

import (
	"inventory-service/internal/util"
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
	products := r.Group("/products")
	{
		products.POST("", h.CreateProduct)
		products.GET("", h.GetAllProducts)
		products.GET("/:id", h.GetProductByID)
		products.PUT("/:id", h.UpdateProduct)
		products.DELETE("/:id", h.DeleteProduct)
		products.GET("/:id/stock", h.GetStock)
		products.PUT("/:id/stock", h.UpdateStock)
	}

	categories := r.Group("/categories")
	{
		categories.POST("", h.CreateCategory)
		categories.GET("", h.GetAllCategories)
		categories.GET("/:id", h.GetCategoryByID)
		categories.PUT("/:id", h.UpdateCategory)
		categories.DELETE("/:id", h.DeleteCategory)
	}
}

func (h *Handler) CreateProduct(c *gin.Context) {
	var p Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}
	if err := h.service.CreateProduct(c.Request.Context(), &p); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, util.Success("Product created successfully", p))
}

func (h *Handler) GetAllProducts(c *gin.Context) {
	products, err := h.service.GetAllProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("Products retrieved successfully", products))
}

func (h *Handler) GetProductByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	p, err := h.service.GetProductByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("Product not found"))
		return
	}
	c.JSON(http.StatusOK, util.Success("Product retrieved successfully", p))
}

func (h *Handler) UpdateProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var p Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}
	p.ID = id
	if err := h.service.UpdateProduct(c.Request.Context(), &p); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("Product updated successfully", p))
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.service.DeleteProduct(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success[any]("Product deleted successfully", nil))
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var cat Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}
	if err := h.service.CreateCategory(c.Request.Context(), &cat); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, util.Success("Category created successfully", cat))
}

func (h *Handler) GetAllCategories(c *gin.Context) {
	categories, err := h.service.GetAllCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("Categories retrieved successfully", categories))
}

func (h *Handler) GetCategoryByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	cat, err := h.service.GetCategoryByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("Category not found"))
		return
	}
	c.JSON(http.StatusOK, util.Success("Category retrieved successfully", cat))
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var cat Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}
	cat.ID = id
	if err := h.service.UpdateCategory(c.Request.Context(), &cat); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("Category updated successfully", cat))
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.service.DeleteCategory(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success[any]("Category deleted successfully", nil))
}

func (h *Handler) GetStock(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	stock, err := h.service.GetStock(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("Stock not found"))
		return
	}
	c.JSON(http.StatusOK, util.Success("Stock retrieved successfully", stock))
}

func (h *Handler) UpdateStock(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Quantity int32 `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error(err.Error()))
		return
	}
	if err := h.service.UpdateStock(c.Request.Context(), id, req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success[any]("Stock updated successfully", nil))
}
