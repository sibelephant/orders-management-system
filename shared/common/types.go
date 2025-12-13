package common

import "time"

// Order represents a customer order
type Order struct {
	ID         string    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	CustomerID string    `json:"customer_id" example:"customer123"`
	Items      []Item    `json:"items"`
	Total      float64   `json:"total" example:"25.98"`
	Status     string    `json:"status" example:"pending"`
	CreatedAt  time.Time `json:"created_at" example:"2023-12-13T10:30:00Z"`
}

// Item represents an order item
type Item struct {
	ID       string  `json:"id" example:"item1"`
	Name     string  `json:"name" example:"Pizza"`
	Price    float64 `json:"price" example:"12.99"`
	Quantity int     `json:"quantity" example:"2"`
}

// Payment represents a payment transaction
type Payment struct {
	ID      string  `json:"id" example:"pay123"`
	OrderID string  `json:"order_id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Amount  float64 `json:"amount" example:"25.98"`
	Status  string  `json:"status" example:"completed"`
}

// Stock represents inventory information
type Stock struct {
	ItemID   string `json:"item_id" example:"item1"`
	Quantity int    `json:"quantity" example:"100"`
}
