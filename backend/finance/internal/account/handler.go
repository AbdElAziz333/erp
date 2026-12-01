package account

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
	accounts := r.Group("/accounts")

	accounts.GET("/", h.GetAll)
	accounts.GET("/:id", h.GetById)
	accounts.POST("/", h.Create)
	accounts.PATCH("/:id", h.Update)
	accounts.DELETE("/:id", h.Delete)
}

func (h *Handler) GetAll(c *gin.Context) {
	accounts, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to fetch accounts: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("fetched accounts successfully", accounts))
}

func (h *Handler) GetById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid account id format: "+err.Error()))
		return
	}
	account, err := h.service.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("account not found: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("fetched account successfully", account))
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}

	if err := h.service.Create(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to create account: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, util.Success[any]("account created successfully", nil))
}

func (h *Handler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid account id format: "+err.Error()))
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}
	req.ID = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to update account: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.Success[any]("account updated successfully", nil))
}

func (h *Handler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid account id format: "+err.Error()))
		return
	}

	if err := h.service.DeleteById(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to delete account: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.Success[any]("account deleted successfully", nil))
}
