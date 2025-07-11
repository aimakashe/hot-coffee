package handler

import (
	"hot-coffee/internal/service"
)

// OrderHandler handles HTTP requests for orders.
type orderHandler struct {
	orderService service.OrderService
}

// NewOrderHandler creates a new OrderHandler instance.
func NewOrderHandler(s service.OrderService) OrderHandler {
	return &orderHandler{
		orderService: s,
	}
}

// TODO: Implement OrderHandler methods (CreateOrder, GetAllOrders, etc.)
