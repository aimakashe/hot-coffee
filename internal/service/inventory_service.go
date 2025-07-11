package service

import (
	"hot-coffee/internal/dal"
)

// InventoryService manages inventory-related business logic.
type inventoryService struct {
	inventoryRepo dal.InventoryRepository
}

// NewInventoryService creates a new InventoryService instance.
func NewInventoryService(inventoryRepo dal.InventoryRepository) InventoryService {
	return &inventoryService{
		inventoryRepo: inventoryRepo,
	}
}

// TODO: Implement InventoryService methods (GetAllInventoryItems, AddInventoryItem, etc.)
