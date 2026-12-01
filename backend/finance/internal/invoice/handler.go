package invoice

import (
	"aziz.dev/pkg/util"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	invoices := r.Group("/invoices")

	invoices.GET("/", h.GetAll)
	invoices.GET("/:id", h.GetById)
	invoices.GET("/:id/pdf", h.GetInvoicePdf)
	invoices.POST("/", h.Create)
	invoices.POST("/:id/actions", h.InvoiceActions)
	invoices.PATCH("/:id", h.Update)
}

func (h *Handler) GetAll(c *gin.Context) {
	// Dummy user ID for now since auth middleware is likely to inject it, but we extract from context if exists
	// Here we'll pass nil UUID or parse from somewhere if we have standard auth, but let's pass a dummy
	invoices, err := h.service.GetAll(c.Request.Context(), uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to fetch invoices: "+err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, util.Success("invoices fetched successfully", invoices))
}

func (h *Handler) GetById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid invoice id format: "+err.Error()))
		return
	}

	invoice, err := h.service.GetById(c.Request.Context(), uuid.Nil, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("invoice not found: "+err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, util.Success("invoice fetched successfully", invoice))
}

func (h *Handler) GetInvoicePdf(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid invoice id format: "+err.Error()))
		return
	}
	pdfRes, err := h.service.GetInvoicePdf(c.Request.Context(), uuid.Nil, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to generate invoice pdf: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("invoice pdf fetched successfully", pdfRes))
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}
	invoice, err := h.service.Create(c.Request.Context(), uuid.Nil, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to create invoice: "+err.Error()))
		return
	}
	c.JSON(http.StatusCreated, util.Success("invoice created successfully", invoice))
}

func (h *Handler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid invoice id format: "+err.Error()))
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}
	req.ID = id
	invoice, err := h.service.Update(c.Request.Context(), uuid.Nil, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to update invoice: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("invoice updated successfully", invoice))
}

func (h *Handler) InvoiceActions(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid invoice id format: "+err.Error()))
		return
	}
	actionRes, err := h.service.InvoiceActions(c.Request.Context(), uuid.Nil, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to perform invoice actions: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("invoice actions performed successfully", actionRes))
}
