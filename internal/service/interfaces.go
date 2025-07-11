package service

import "hot-coffee/models" // Adjust the import path based on your module name

// OrderService defines the interface for order-related business logic.
type OrderService interface {
	CreateOrder(order models.Order) (*models.Order, error)
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(id string) (*models.Order, error)
	UpdateOrder(order models.Order) (*models.Order, error)
	DeleteOrder(id string) error
	CloseOrder(id string) (*models.Order, error)
}

// MenuItemService defines the interface for menu item-related business logic.
type MenuItemService interface {
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	AddMenuItem(item models.MenuItem) (*models.MenuItem, error)
	UpdateMenuItem(item models.MenuItem) (*models.MenuItem, error)
	DeleteMenuItem(id string) error
}

// InventoryService defines the interface for inventory-related business logic.
type InventoryService interface {
	GetAllInventoryItems() ([]models.InventoryItem, error)
	GetInventoryItemByID(id string) (*models.InventoryItem, error)
	AddInventoryItem(item models.InventoryItem) (*models.InventoryItem, error)
	UpdateInventoryItem(item models.InventoryItem) (*models.InventoryItem, error)
	DeleteInventoryItem(id string) error
	CheckAvailability(ingredientID string, quantity float64) error // Used by OrderService
	UpdateQuantity(ingredientID string, quantity float64) error    // Used by OrderService for deduction
}

// ReportService defines the interface for reporting and aggregation business logic.
type ReportService interface {
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopularMenuItem, error)
}
