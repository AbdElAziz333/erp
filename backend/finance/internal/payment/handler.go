package payment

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
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	payments := r.Group("/payments")

	payments.GET("/", h.GetAll)
	payments.GET("/:id", h.GetById)
	payments.POST("/", h.Create)
	payments.POST("/:id/refund", h.Refund)
}

func (h *Handler) GetAll(c *gin.Context) {
	payments, err := h.service.GetAll(c.Request.Context(), uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to fetch payments: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("payments fetched successfully", payments))
}

func (h *Handler) GetById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid payment id format: "+err.Error()))
		return
	}

	payment, err := h.service.GetById(c.Request.Context(), uuid.Nil, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("payment not found: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("payment fetched successfully", payment))
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}

	payment, err := h.service.Create(c.Request.Context(), uuid.Nil, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to create payment: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, util.Success("payment created successfully", payment))
}

func (h *Handler) Refund(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid payment id format: "+err.Error()))
		return
	}

	payment, err := h.service.Refund(c.Request.Context(), uuid.Nil, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to refund payment: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.Success("payment refunded successfully", payment))
}
