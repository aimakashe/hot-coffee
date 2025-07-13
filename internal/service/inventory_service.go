package service

import (
	"fmt"
	"log/slog"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type inventoryService struct {
	inventoryRepo dal.InventoryRepository
}

func NewInventoryService(inventoryRepo dal.InventoryRepository) InventoryService {
	return &inventoryService{
		inventoryRepo: inventoryRepo,
	}
}

func (s *inventoryService) GetAllInventoryItems() ([]models.InventoryItem, error) {
	slog.Info("Fetching all inventory items")
	// ИСПРАВЛЕНО: было GetAllInventoryItems
	items, err := s.inventoryRepo.GetAll()
	if err != nil {
		slog.Error("Failed to retrieve all inventory items from repository", "error", err)
		return nil, fmt.Errorf("failed to get all inventory items: %w", err)
	}
	slog.Info("Successfully fetched all inventory items", "count", len(items))
	return items, nil
}

func (s *inventoryService) GetInventoryItemByID(id string) (*models.InventoryItem, error) {
	slog.Info("Fetching inventory item by ID", "ingredientID", id)
	// ИСПРАВЛЕНО: было GetInventoryItemByID
	item, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		slog.Error("Failed to retrieve inventory item by ID from repository", "ingredientID", id, "error", err)
		return nil, err
	}
	slog.Info("Successfully fetched inventory item by ID", "ingredientID", id)
	return item, nil
}

func (s *inventoryService) AddInventoryItem(item models.InventoryItem) (*models.InventoryItem, error) {
	slog.Info("Attempting to add new inventory item", "ingredientID", item.IngredientID)

	if item.IngredientID == "" || item.Name == "" || item.Quantity < 0 || item.Unit == "" {
		slog.Warn("Validation error: Invalid inventory item data", "item", item)
		return nil, models.ErrInvalidInput
	}

	// ИСПРАВЛЕНО: было GetInventoryItemByID
	existingItem, err := s.inventoryRepo.GetByID(item.IngredientID)
	if err != nil && err != models.ErrInventoryItemNotFound {
		return nil, fmt.Errorf("failed to check existing inventory item: %w", err)
	}
	if existingItem != nil {
		return nil, fmt.Errorf("inventory item with ID '%s' already exists", item.IngredientID)
	}

	// ИСПРАВЛЕНО: было AddInventoryItem
	if err := s.inventoryRepo.Create(item); err != nil {
		slog.Error("Failed to add inventory item to repository", "ingredientID", item.IngredientID, "error", err)
		return nil, fmt.Errorf("failed to add inventory item: %w", err)
	}
	slog.Info("Inventory item successfully added", "ingredientID", item.IngredientID)
	return &item, nil
}

func (s *inventoryService) UpdateInventoryItem(updatedItem models.InventoryItem) (*models.InventoryItem, error) {
	slog.Info("Attempting to update inventory item", "ingredientID", updatedItem.IngredientID)

	if updatedItem.IngredientID == "" || updatedItem.Name == "" || updatedItem.Quantity < 0 || updatedItem.Unit == "" {
		slog.Warn("Validation error: Invalid inventory item data for update", "item", updatedItem)
		return nil, models.ErrInvalidInput
	}

	// ИСПРАВЛЕНО: было UpdateInventoryItem
	if err := s.inventoryRepo.Update(updatedItem); err != nil {
		slog.Error("Failed to update inventory item in repository", "ingredientID", updatedItem.IngredientID, "error", err)
		return nil, fmt.Errorf("failed to update inventory item: %w", err)
	}
	slog.Info("Inventory item successfully updated", "ingredientID", updatedItem.IngredientID)
	return &updatedItem, nil
}

func (s *inventoryService) DeleteInventoryItem(id string) error {
	slog.Info("Attempting to delete inventory item", "ingredientID", id)

	// ИСПРАВЛЕНО: было DeleteInventoryItem
	if err := s.inventoryRepo.Delete(id); err != nil {
		slog.Error("Failed to delete inventory item from repository", "ingredientID", id, "error", err)
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}
	slog.Info("Inventory item successfully deleted", "ingredientID", id)
	return nil
}

// Методы CheckAvailability и UpdateQuantity остаются без изменений,
// так как они являются частью бизнес-логики самого сервиса, а не репозитория.
func (s *inventoryService) CheckAvailability(ingredientID string, quantity float64) error {
	slog.Debug("Checking availability for ingredient", "ingredientID", ingredientID, "quantity", quantity)
	// ИСПРАВЛЕНО: было GetInventoryItemByID
	item, err := s.inventoryRepo.GetByID(ingredientID)
	if err != nil {
		return fmt.Errorf("ingredient '%s' not found in inventory: %w", ingredientID, err)
	}
	if !item.HasSufficientQuantity(quantity) {
		return &models.InsufficientInventoryError{
			IngredientID: item.IngredientID,
			Required:     quantity,
			Available:    item.Quantity,
			Unit:         item.Unit,
		}
	}
	return nil
}

func (s *inventoryService) AdjustInventoryQuantity(ingredientID string, delta float64) error {
	slog.Debug("Adjusting quantity for inventory item", "ingredientID", ingredientID, "delta", delta)
	item, err := s.inventoryRepo.GetByID(ingredientID)
	if err != nil {
		return fmt.Errorf("ingredient '%s' not found for quantity adjustment: %w", ingredientID, err)
	}

	item.Quantity += delta // Логика остается той же, но теперь она соответствует названию

	// Защита от отрицательного количества
	if item.Quantity < 0 {
		item.Quantity = 0
	}

	if err := s.inventoryRepo.Update(*item); err != nil {
		return fmt.Errorf("failed to adjust inventory quantity for '%s': %w", ingredientID, err)
	}
	slog.Info("Inventory quantity adjusted successfully", "ingredientID", ingredientID, "newQuantity", item.Quantity)
	return nil
}
