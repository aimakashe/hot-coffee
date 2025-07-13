package service

import (
	"fmt"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type menuService struct {
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewMenuService(menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) MenuService {
	return &menuService{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *menuService) validateMenuItem(item *models.MenuItem) error {
	if item.Name == "" {
		return fmt.Errorf("menu item name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("menu item price must be positive")
	}
	if len(item.Ingredients) == 0 {
		return fmt.Errorf("menu item must have at least one ingredient")
	}

	for _, ingredient := range item.Ingredients {
		_, err := s.inventoryRepo.GetByID(ingredient.IngredientID)
		if err != nil {
			return fmt.Errorf("ingredient with id '%s' not found in inventory", ingredient.IngredientID)
		}
	}
	return nil
}

func (s *menuService) GetAllMenuItems() ([]models.MenuItem, error) {
	return s.menuRepo.GetAll()
}

func (s *menuService) GetMenuItemByID(id string) (*models.MenuItem, error) {
	return s.menuRepo.GetByID(id)
}

func (s *menuService) AddMenuItem(menuItem models.MenuItem) (*models.MenuItem, error) {
	if err := s.validateMenuItem(&menuItem); err != nil {
		return nil, err
	}
	if err := s.menuRepo.Create(menuItem); err != nil {
		return nil, err
	}
	return &menuItem, nil
}

func (s *menuService) UpdateMenuItem(menuItem models.MenuItem) (*models.MenuItem, error) {
	_, err := s.menuRepo.GetByID(menuItem.ID)
	if err != nil {
		return nil, err
	}
	if err := s.validateMenuItem(&menuItem); err != nil {
		return nil, err
	}
	if err := s.menuRepo.Update(menuItem); err != nil {
		return nil, err
	}
	return &menuItem, nil
}

func (s *menuService) DeleteMenuItem(id string) error {
	return s.menuRepo.Delete(id)
}
