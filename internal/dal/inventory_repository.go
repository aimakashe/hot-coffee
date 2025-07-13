// internal/dal/inventory_repository.go
package dal

import (
	"fmt"

	"hot-coffee/models"
)

type inventoryRepository struct {
	filePath string
}

func NewInventoryRepository(filePath string) InventoryRepository {
	return &inventoryRepository{filePath: filePath}
}

func (r *inventoryRepository) GetAll() ([]models.InventoryItem, error) {
	var items []models.InventoryItem
	err := LoadFromJSONFile(r.filePath, &items)
	return items, err
}

func (r *inventoryRepository) GetByID(id string) (*models.InventoryItem, error) {
	items, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.IngredientID == id {
			return &item, nil
		}
	}
	return nil, models.ErrInventoryItemNotFound
}

func (r *inventoryRepository) Create(item models.InventoryItem) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	for _, existingItem := range items {
		if existingItem.IngredientID == item.IngredientID {
			return fmt.Errorf("inventory item with id '%s' already exists", item.IngredientID)
		}
	}
	items = append(items, item)
	return SaveToJSONFile(r.filePath, items)
}

func (r *inventoryRepository) Update(updatedItem models.InventoryItem) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	found := false
	for i, item := range items {
		if item.IngredientID == updatedItem.IngredientID {
			items[i] = updatedItem
			found = true
			break
		}
	}
	if !found {
		return models.ErrInventoryItemNotFound
	}
	return SaveToJSONFile(r.filePath, items)
}

func (r *inventoryRepository) Delete(id string) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	var newItems []models.InventoryItem
	found := false
	for _, item := range items {
		if item.IngredientID == id {
			found = true
			continue
		}
		newItems = append(newItems, item)
	}
	if !found {
		return models.ErrInventoryItemNotFound
	}
	return SaveToJSONFile(r.filePath, newItems)
}
