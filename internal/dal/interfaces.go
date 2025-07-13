// internal/dal/interfaces.go
package dal

import "hot-coffee/models"

// Определяем стандартные имена методов: GetAll, GetByID, Create, Update, Delete

type OrderRepository interface {
	GetAll() ([]models.Order, error)
	GetByID(id string) (*models.Order, error)
	Create(order models.Order) error
	Update(order models.Order) error
	Delete(id string) error
}

type MenuRepository interface {
	GetAll() ([]models.MenuItem, error)
	GetByID(id string) (*models.MenuItem, error)
	Create(item models.MenuItem) error
	Update(item models.MenuItem) error
	Delete(id string) error
}

type InventoryRepository interface {
	GetAll() ([]models.InventoryItem, error)
	GetByID(id string) (*models.InventoryItem, error)
	Create(item models.InventoryItem) error
	Update(item models.InventoryItem) error
	Delete(id string) error
}
