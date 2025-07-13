// fileName: internal/service/interfaces.go
// [ИСПРАВЛЕННЫЙ КОД]

package service

import "hot-coffee/models"

// OrderService ...
type OrderService interface {
	// Принимаем указатель
	CreateOrder(order *models.Order) (*models.Order, error)
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(id string) (*models.Order, error)
	UpdateOrder(order models.Order) (*models.Order, error)
	DeleteOrder(id string) error
	CloseOrder(id string) (*models.Order, error)
}

// MenuService ...
type MenuService interface {
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	AddMenuItem(item models.MenuItem) (*models.MenuItem, error)
	UpdateMenuItem(item models.MenuItem) (*models.MenuItem, error)
	DeleteMenuItem(id string) error
}

// InventoryService ...
type InventoryService interface {
	GetAllInventoryItems() ([]models.InventoryItem, error)
	GetInventoryItemByID(id string) (*models.InventoryItem, error)
	AddInventoryItem(item models.InventoryItem) (*models.InventoryItem, error)
	UpdateInventoryItem(item models.InventoryItem) (*models.InventoryItem, error)
	DeleteInventoryItem(id string) error
	CheckAvailability(ingredientID string, quantity float64) error
	// Переименовываем метод здесь, чтобы он соответствовал реализации
	AdjustInventoryQuantity(ingredientID string, delta float64) error
}

// ReportService ...
type ReportService interface {
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopularMenuItem, error)
}
