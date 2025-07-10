package models

import "time"

// Order represents a customer order
type Order struct {
	ID           string      `json:"order_id"`
	CustomerName string      `json:"customer_name"`
	Items        []OrderItem `json:"items"`
	Status       string      `json:"status"`
	CreatedAt    string      `json:"created_at"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// OrderStatus constants
const (
	OrderStatusOpen   = "open"
	OrderStatusClosed = "closed"
)

// NewOrder creates a new order with default values
func NewOrder(customerName string, items []OrderItem) *Order {
	return &Order{
		ID:           generateOrderID(),
		CustomerName: customerName,
		Items:        items,
		Status:       OrderStatusOpen,
		CreatedAt:    time.Now().Format(time.RFC3339),
	}
}

// generateOrderID generates a unique order ID
func generateOrderID() string {
	return "order_" + time.Now().Format("20060102_150405")
}
