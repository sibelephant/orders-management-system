package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"shared/common"
)

type Handler struct {
	config *common.Config
}

type CreateOrderRequest struct {
	Items []common.Item `json:"items" binding:"required" example:"[{\"id\":\"item1\",\"name\":\"Pizza\",\"price\":12.99,\"quantity\":2}]"`
}

type ProcessPaymentRequest struct {
	OrderID string  `json:"order_id" binding:"required" example:"123e4567-e89b-12d3-a456-426614174000"`
	Amount  float64 `json:"amount" binding:"required" example:"25.98"`
}

type UpdateStockRequest struct {
	ItemID   string `json:"item_id" binding:"required" example:"item1"`
	Quantity int    `json:"quantity" binding:"required" example:"50"`
}

type KitchenOrderRequest struct {
	OrderID string `json:"order_id" binding:"required" example:"123e4567-e89b-12d3-a456-426614174000"`
	Action  string `json:"action" binding:"required" example:"prepare"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request body"`
}

type HealthResponse struct {
	Status  string `json:"status" example:"healthy"`
	Service string `json:"service" example:"gateway"`
}

type SuccessResponse struct {
	Message string `json:"message" example:"operation completed successfully"`
}

func NewHandler(config *common.Config) *Handler {
	return &Handler{config: config}
}

func (h *Handler) SetupRoutes() *gin.Engine {
	r := gin.Default()
	
	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	r.GET("/health", h.HealthCheck)
	
	// API routes
	api := r.Group("/api")
	{
		// Orders
		api.POST("/customers/:customerID/orders", h.CreateOrder)
		api.GET("/orders/:id", h.GetOrder)
		
		// Payments
		api.POST("/payments", h.ProcessPayment)
		api.GET("/payments/:id", h.GetPayment)
		
		// Stock
		api.GET("/stock/:itemID", h.GetStock)
		api.PUT("/stock/:itemID", h.UpdateStock)
		
		// Kitchen
		api.POST("/kitchen/orders", h.KitchenOrder)
		api.GET("/kitchen/status/:orderID", h.GetKitchenStatus)
	}
	
	return r
}

// HealthCheck godoc
// @Summary Health check
// @Description Check if the gateway service is healthy
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "healthy",
		Service: "gateway",
	})
}

// CreateOrder godoc
// @Summary Create a new order
// @Description Create a new order for a customer
// @Tags orders
// @Accept json
// @Produce json
// @Param customerID path string true "Customer ID" example("customer123")
// @Param order body CreateOrderRequest true "Order details"
// @Success 201 {object} common.Order
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/customers/{customerID}/orders [post]
func (h *Handler) CreateOrder(c *gin.Context) {
	customerID := c.Param("customerID")
	
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}
	
	order := common.Order{
		CustomerID: customerID,
		Items:      req.Items,
	}
	
	orderData, _ := json.Marshal(order)
	resp, err := http.Post(h.config.OrdersURL+"/api/v1/orders", "application/json", bytes.NewBuffer(orderData))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create order"})
		return
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	var createdOrder common.Order
	json.Unmarshal(body, &createdOrder)
	
	c.JSON(resp.StatusCode, createdOrder)
}

// GetOrder godoc
// @Summary Get an order by ID
// @Description Retrieve an order by its ID
// @Tags orders
// @Accept json
// @Produce json
// @Param id path string true "Order ID" example("123e4567-e89b-12d3-a456-426614174000")
// @Success 200 {object} common.Order
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/orders/{id} [get]
func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/orders/%s", h.config.OrdersURL, id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get order"})
		return
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode == http.StatusNotFound {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "order not found"})
		return
	}
	
	var order common.Order
	json.Unmarshal(body, &order)
	
	c.JSON(resp.StatusCode, order)
}

// ProcessPayment godoc
// @Summary Process a payment
// @Description Process payment for an order
// @Tags payments
// @Accept json
// @Produce json
// @Param payment body ProcessPaymentRequest true "Payment details"
// @Success 201 {object} common.Payment
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/payments [post]
func (h *Handler) ProcessPayment(c *gin.Context) {
	var req ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}
	
	payment := common.Payment{
		OrderID: req.OrderID,
		Amount:  req.Amount,
		Status:  "processing",
	}
	
	c.JSON(http.StatusCreated, payment)
}

// GetPayment godoc
// @Summary Get payment by ID
// @Description Retrieve payment information by payment ID
// @Tags payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID" example("pay123")
// @Success 200 {object} common.Payment
// @Failure 404 {object} ErrorResponse
// @Router /api/payments/{id} [get]
func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")
	
	payment := common.Payment{
		ID:      id,
		OrderID: "123e4567-e89b-12d3-a456-426614174000",
		Amount:  25.98,
		Status:  "completed",
	}
	
	c.JSON(http.StatusOK, payment)
}

// GetStock godoc
// @Summary Get stock information
// @Description Get current stock level for an item
// @Tags stock
// @Accept json
// @Produce json
// @Param itemID path string true "Item ID" example("item1")
// @Success 200 {object} common.Stock
// @Failure 404 {object} ErrorResponse
// @Router /api/stock/{itemID} [get]
func (h *Handler) GetStock(c *gin.Context) {
	itemID := c.Param("itemID")
	
	stock := common.Stock{
		ItemID:   itemID,
		Quantity: 100,
	}
	
	c.JSON(http.StatusOK, stock)
}

// UpdateStock godoc
// @Summary Update stock quantity
// @Description Update the stock quantity for an item
// @Tags stock
// @Accept json
// @Produce json
// @Param itemID path string true "Item ID" example("item1")
// @Param stock body UpdateStockRequest true "Stock update details"
// @Success 200 {object} common.Stock
// @Failure 400 {object} ErrorResponse
// @Router /api/stock/{itemID} [put]
func (h *Handler) UpdateStock(c *gin.Context) {
	itemID := c.Param("itemID")
	
	var req UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}
	
	stock := common.Stock{
		ItemID:   itemID,
		Quantity: req.Quantity,
	}
	
	c.JSON(http.StatusOK, stock)
}

// KitchenOrder godoc
// @Summary Send order to kitchen
// @Description Send an order to the kitchen for preparation
// @Tags kitchen
// @Accept json
// @Produce json
// @Param order body KitchenOrderRequest true "Kitchen order details"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/kitchen/orders [post]
func (h *Handler) KitchenOrder(c *gin.Context) {
	var req KitchenOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}
	
	c.JSON(http.StatusOK, SuccessResponse{
		Message: fmt.Sprintf("Order %s sent to kitchen for %s", req.OrderID, req.Action),
	})
}

// GetKitchenStatus godoc
// @Summary Get kitchen order status
// @Description Get the preparation status of an order in the kitchen
// @Tags kitchen
// @Accept json
// @Produce json
// @Param orderID path string true "Order ID" example("123e4567-e89b-12d3-a456-426614174000")
// @Success 200 {object} SuccessResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/kitchen/status/{orderID} [get]
func (h *Handler) GetKitchenStatus(c *gin.Context) {
	orderID := c.Param("orderID")
	
	c.JSON(http.StatusOK, SuccessResponse{
		Message: fmt.Sprintf("Order %s is being prepared", orderID),
	})
}
