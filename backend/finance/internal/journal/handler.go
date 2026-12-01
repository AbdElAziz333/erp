package journal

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
	journals := r.Group("/journals")

	journals.GET("/", h.GetAll)
	journals.GET("/:id", h.GetById)
	journals.POST("/", h.Create)
	journals.PATCH("/:id", h.Update)
	journals.DELETE("/:id", h.Delete)
}

func (h *Handler) GetAll(c *gin.Context) {
	journals, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to fetch journals: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("fetched journals successfully", journals))
}

func (h *Handler) GetById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid journal id format: "+err.Error()))
		return
	}
	journal, err := h.service.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.Error("journal not found: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.Success("fetched journal successfully", journal))
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}

	if err := h.service.Create(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to create journal: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, util.Success[any]("journal created successfully", nil))
}

func (h *Handler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid journal id format: "+err.Error()))
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid request body: "+err.Error()))
		return
	}
	req.ID = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to update journal: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.Success[any]("journal updated successfully", nil))
}

func (h *Handler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.Error("invalid journal id format: "+err.Error()))
		return
	}

	if err := h.service.DeleteById(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.Error("failed to delete journal: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.Success[any]("journal deleted successfully", nil))
}
