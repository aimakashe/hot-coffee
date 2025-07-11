package dal

import "hot-coffee/models" // Adjust the import path based on your module name

// OrderRepository defines the interface for order data operations.
type OrderRepository interface {
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(id string) (*models.Order, error)
	CreateOrder(order models.Order) error
	UpdateOrder(order models.Order) error
	DeleteOrder(id string) error
}

// MenuItemRepository defines the interface for menu item data operations.
type MenuItemRepository interface {
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	AddMenuItem(item models.MenuItem) error
	UpdateMenuItem(item models.MenuItem) error
	DeleteMenuItem(id string) error
}

// InventoryRepository defines the interface for inventory item data operations.
type InventoryRepository interface {
	GetAllInventoryItems() ([]models.InventoryItem, error)
	GetInventoryItemByID(id string) (*models.InventoryItem, error)
	AddInventoryItem(item models.InventoryItem) error
	UpdateInventoryItem(item models.InventoryItem) error
	DeleteInventoryItem(id string) error
}
