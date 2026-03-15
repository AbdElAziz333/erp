package product

import "github.com/gin-gonic/gin"

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	router := r.Group("")
	router.GET("/products", h.Get)
	router.GET("/products/:id", h.GetById)
	router.POST("/products", h.Create)
	router.PUT("/product/:id", h.Update)
	router.GET("/stocks/low-stock", h.LowStock)
	router.POST("/stocks/receive", h.StockReceive)
	router.POST("/stocks/commit", h.CommitStock)
}

func (h *Handler) Get(ctx *gin.Context) {

}

func (h *Handler) GetById(ctx *gin.Context) {

}

func (h *Handler) Create(ctx *gin.Context) {

}

func (h *Handler) Update(ctx *gin.Context) {

}

func (h *Handler) LowStock(ctx *gin.Context) {

}

func (h *Handler) StockReceive(ctx *gin.Context) {

}

func (h *Handler) CommitStock(ctx *gin.Context) {

}