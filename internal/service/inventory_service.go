package service

import (
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"log/slog"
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

// GetAllInventoryItems retrieves all inventory items.
func (s *inventoryService) GetAllInventoryItems() ([]models.InventoryItem, error) {
	slog.Info("Fetching all inventory items")
	items, err := s.inventoryRepo.GetAllInventoryItems()
	if err != nil {
		slog.Error("Failed to retrieve all inventory items from repository", "error", err)
		return nil, fmt.Errorf("failed to get all inventory items: %w", err)
	}
	slog.Info("Successfully fetched all inventory items", "count", len(items))
	return items, nil
}

// GetInventoryItemByID retrieves an inventory item by its ID.
func (s *inventoryService) GetInventoryItemByID(id string) (*models.InventoryItem, error) {
	slog.Info("Fetching inventory item by ID", "ingredientID", id)
	item, err := s.inventoryRepo.GetInventoryItemByID(id)
	if err != nil {
		slog.Error("Failed to retrieve inventory item by ID from repository", "ingredientID", id, "error", err)
		return nil, err // Propagate ErrInventoryItemNotFound directly
	}
	slog.Info("Successfully fetched inventory item by ID", "ingredientID", id)
	return item, nil
}

// AddInventoryItem adds a new inventory item.
func (s *inventoryService) AddInventoryItem(item models.InventoryItem) (*models.InventoryItem, error) {
	slog.Info("Attempting to add new inventory item", "ingredientID", item.IngredientID)

	// Basic validation for new item
	if item.IngredientID == "" || item.Name == "" || item.Quantity < 0 || item.Unit == "" {
		slog.Warn("Validation error: Invalid inventory item data", "item", item)
		return nil, models.ErrInvalidInput
	}

	// Check if an item with this ID already exists
	existingItem, err := s.inventoryRepo.GetInventoryItemByID(item.IngredientID)
	if err != nil && err != models.ErrInventoryItemNotFound {
		slog.Error("Error checking for existing inventory item", "ingredientID", item.IngredientID, "error", err)
		return nil, fmt.Errorf("failed to check existing inventory item: %w", err)
	}
	if existingItem != nil {
		slog.Warn("Attempted to add inventory item with existing ID", "ingredientID", item.IngredientID)
		return nil, fmt.Errorf("inventory item with ID '%s' already exists", item.IngredientID) // More specific error
	}

	if err := s.inventoryRepo.AddInventoryItem(item); err != nil {
		slog.Error("Failed to add inventory item to repository", "ingredientID", item.IngredientID, "error", err)
		return nil, fmt.Errorf("failed to add inventory item: %w", err)
	}
	slog.Info("Inventory item successfully added", "ingredientID", item.IngredientID)
	return &item, nil
}

// UpdateInventoryItem updates an existing inventory item.
func (s *inventoryService) UpdateInventoryItem(updatedItem models.InventoryItem) (*models.InventoryItem, error) {
	slog.Info("Attempting to update inventory item", "ingredientID", updatedItem.IngredientID)

	// Basic validation for updated item
	if updatedItem.IngredientID == "" || updatedItem.Name == "" || updatedItem.Quantity < 0 || updatedItem.Unit == "" {
		slog.Warn("Validation error: Invalid inventory item data for update", "item", updatedItem)
		return nil, models.ErrInvalidInput
	}

	// Ensure the item exists before attempting to update
	_, err := s.inventoryRepo.GetInventoryItemByID(updatedItem.IngredientID)
	if err != nil {
		slog.Error("Inventory item not found for update", "ingredientID", updatedItem.IngredientID, "error", err)
		return nil, err // Propagate ErrInventoryItemNotFound
	}

	if err := s.inventoryRepo.UpdateInventoryItem(updatedItem); err != nil {
		slog.Error("Failed to update inventory item in repository", "ingredientID", updatedItem.IngredientID, "error", err)
		return nil, fmt.Errorf("failed to update inventory item: %w", err)
	}
	slog.Info("Inventory item successfully updated", "ingredientID", updatedItem.IngredientID)
	return &updatedItem, nil
}

// DeleteInventoryItem deletes an inventory item by its ID.
func (s *inventoryService) DeleteInventoryItem(id string) error {
	slog.Info("Attempting to delete inventory item", "ingredientID", id)

	// Ensure the item exists before attempting to delete
	_, err := s.inventoryRepo.GetInventoryItemByID(id)
	if err != nil {
		slog.Error("Inventory item not found for deletion", "ingredientID", id, "error", err)
		return err // Propagate ErrInventoryItemNotFound
	}

	if err := s.inventoryRepo.DeleteInventoryItem(id); err != nil {
		slog.Error("Failed to delete inventory item from repository", "ingredientID", id, "error", err)
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}
	slog.Info("Inventory item successfully deleted", "ingredientID", id)
	return nil
}

// CheckAvailability checks if a given quantity of an ingredient is available.
func (s *inventoryService) CheckAvailability(ingredientID string, quantity float64) error {
	slog.Debug("Checking availability for ingredient", "ingredientID", ingredientID, "quantity", quantity)
	item, err := s.inventoryRepo.GetInventoryItemByID(ingredientID)
	if err != nil {
		slog.Error("Ingredient not found when checking availability", "ingredientID", ingredientID, "error", err)
		return fmt.Errorf("ingredient '%s' not found in inventory: %w", ingredientID, err)
	}
	if item == nil {
		slog.Error("Inventory item is nil during availability check", "ingredientID", ingredientID)
		return fmt.Errorf("internal error: inventory item lookup failed for %s", ingredientID)
	}

	if !item.HasSufficientQuantity(quantity) {
		slog.Warn("Insufficient inventory during availability check",
			"ingredientID", ingredientID, "required", quantity, "available", item.Quantity)
		return &models.InsufficientInventoryError{
			IngredientID: item.IngredientID,
			Required:     quantity,
			Available:    item.Quantity,
			Unit:         item.Unit,
		}
	}
	slog.Debug("Sufficient quantity available", "ingredientID", ingredientID, "available", item.Quantity)
	return nil
}

// UpdateQuantity updates the quantity of an inventory item (used for deduction/addition).
func (s *inventoryService) UpdateQuantity(ingredientID string, quantity float64) error {
	slog.Debug("Updating quantity for inventory item", "ingredientID", ingredientID, "change", quantity)
	item, err := s.inventoryRepo.GetInventoryItemByID(ingredientID)
	if err != nil {
		slog.Error("Ingredient not found when updating quantity", "ingredientID", ingredientID, "error", err)
		return fmt.Errorf("ingredient '%s' not found in inventory for quantity update: %w", ingredientID, err)
	}
	if item == nil {
		slog.Error("Inventory item is nil during quantity update", "ingredientID", ingredientID)
		return fmt.Errorf("internal error: inventory item lookup failed for %s", ingredientID)
	}

	// This method can be used for both deduction (negative quantity) and addition (positive quantity)
	item.Quantity += quantity // Directly add the quantity (deduct if negative)

	if item.Quantity < 0 {
		slog.Warn("Attempted to set negative inventory quantity, resetting to zero", "ingredientID", ingredientID, "finalQuantity", item.Quantity)
		item.Quantity = 0 // Ensure quantity doesn't go below zero
	}

	if err := s.inventoryRepo.UpdateInventoryItem(*item); err != nil {
		slog.Error("Failed to update inventory item quantity in repository", "ingredientID", ingredientID, "error", err)
		return fmt.Errorf("failed to update inventory quantity for '%s': %w", ingredientID, err)
	}
	slog.Info("Inventory quantity updated successfully", "ingredientID", ingredientID, "newQuantity", item.Quantity)
	return nil
}
