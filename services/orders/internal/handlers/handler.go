package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"services/orders/internal/service"
	"shared/common"
)

type Handler struct {
	orderService service.OrderService
}

func NewHandler(orderService service.OrderService) *Handler {
	return &Handler{orderService: orderService}
}

func (h *Handler) SetupRoutes() *gin.Engine {
	r := gin.Default()
	
	// Health check
	r.GET("/health", h.HealthCheck)
	
	// Orders endpoints
	api := r.Group("/api/v1")
	{
		api.POST("/orders", h.CreateOrder)
		api.GET("/orders/:id", h.GetOrder)
	}
	
	return r
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "orders"})
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var order common.Order
	if err := json.NewDecoder(c.Request.Body).Decode(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	createdOrder, err := h.orderService.CreateOrder(c.Request.Context(), &order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdOrder)
}

func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	
	order, err := h.orderService.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}
