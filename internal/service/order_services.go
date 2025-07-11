package service

import (
	"hot-coffee/internal/dal"
)

// OrderService manages order-related business logic.
type orderService struct {
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuItemRepository  // Needed to get item prices and ingredients
	inventoryRepo dal.InventoryRepository // Needed to check and deduct inventory
}

// NewOrderService creates a new OrderService instance.
func NewOrderService(orderRepo dal.OrderRepository, menuRepo dal.MenuItemRepository, inventoryRepo dal.InventoryRepository) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// TODO: Implement OrderService methods (CreateOrder, GetAllOrders, etc.)
