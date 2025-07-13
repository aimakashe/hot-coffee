// internal/dal/menu_repository.go
package dal

import (
	"fmt"

	"hot-coffee/models"
)

type menuRepository struct {
	filePath string
}

func NewMenuRepository(filePath string) MenuRepository {
	return &menuRepository{filePath: filePath}
}

func (r *menuRepository) GetAll() ([]models.MenuItem, error) {
	var items []models.MenuItem
	err := LoadFromJSONFile(r.filePath, &items)
	return items, err
}

func (r *menuRepository) GetByID(id string) (*models.MenuItem, error) {
	items, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.ID == id {
			return &item, nil
		}
	}
	return nil, models.ErrMenuItemNotFound
}

func (r *menuRepository) Create(item models.MenuItem) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	for _, existingItem := range items {
		if existingItem.ID == item.ID {
			return fmt.Errorf("menu item with id '%s' already exists", item.ID)
		}
	}
	items = append(items, item)
	return SaveToJSONFile(r.filePath, items)
}

func (r *menuRepository) Update(updatedItem models.MenuItem) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	found := false
	for i, item := range items {
		if item.ID == updatedItem.ID {
			items[i] = updatedItem
			found = true
			break
		}
	}
	if !found {
		return models.ErrMenuItemNotFound
	}
	return SaveToJSONFile(r.filePath, items)
}

func (r *menuRepository) Delete(id string) error {
	items, err := r.GetAll()
	if err != nil {
		return err
	}
	var newItems []models.MenuItem
	found := false
	for _, item := range items {
		if item.ID == id {
			found = true
			continue
		}
		newItems = append(newItems, item)
	}
	if !found {
		return models.ErrMenuItemNotFound
	}
	return SaveToJSONFile(r.filePath, newItems)
}
