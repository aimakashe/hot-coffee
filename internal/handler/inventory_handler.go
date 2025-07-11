package handler

import (
	"hot-coffee/internal/service"
)

// InventoryHandler handles HTTP requests for inventory items.
type inventoryHandler struct {
	inventoryService service.InventoryService
}

// NewInventoryHandler creates a new InventoryHandler instance.
func NewInventoryHandler(s service.InventoryService) InventoryHandler {
	return &inventoryHandler{
		inventoryService: s,
	}
}

// TODO: Implement InventoryHandler methods (AddInventoryItem, GetAllInventoryItems, etc.)
